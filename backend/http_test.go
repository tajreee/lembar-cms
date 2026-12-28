package main

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

const ownerArticles = "/api/owner/articles"
const publicArticles = "/api/articles"
const sessionPath = "/api/owner/session"

func TestCoverPublication(t *testing.T) {
	db, base := testAPI(t)
	owner, reader := newClient(t, base), newClient(t, base)
	owner.login(t)
	const png = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+a2ioAAAAASUVORK5CYII="
	bytes, err := base64.StdEncoding.DecodeString(png)
	if err != nil {
		t.Fatal(err)
	}
	item, private, public := ownerArticles+"/1", coverURL(1, false), coverURL(1, true)
	input := payload{"title": "Catatan", "body_md": "Isi", "cover": "data:image/png;base64," + png}
	owner.request(t, "POST", ownerArticles, input, 201)
	reader.request(t, "GET", private, nil, 401)
	reader.request(t, "GET", public, nil, 404)
	owner.request(t, "GET", ownerArticles, nil, 200).equalsJSON(t, []payload{stored(payload{"id": 1, "title": "Catatan", "status": "draft", "cover": private})})
	delete(input, "cover")
	input["status"] = "publish"
	owner.request(t, "PUT", item, input, 200)
	reader.request(t, "GET", publicArticles+"/1", nil, 200).equalsJSON(t, stored(payload{"id": 1, "title": "Catatan", "body_md": "Isi", "cover": public}, published()))
	for _, cl := range []client{reader, newClient(t, base)} {
		if cl.request(t, "GET", public, nil, 200).body != string(bytes) {
			t.Fatal("isi sampul berubah")
		}
	}
	input["cover"] = "data:image/png;base64,YWJj"
	owner.request(t, "PUT", item, input, 422)
	input["cover"] = ""
	input["status"] = "draft"
	execSQL(t, db, `CREATE FUNCTION fail_cover() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'uji'; END $$;
		CREATE TRIGGER fail_cover BEFORE DELETE ON article_cover FOR EACH ROW EXECUTE FUNCTION fail_cover()`)
	owner.request(t, "PUT", item, input, 500)
	reader.request(t, "GET", public, nil, 200)
	execSQL(t, db, "DROP TRIGGER fail_cover ON article_cover")
	delete(input, "cover")
	owner.request(t, "PUT", item, input, 200)
	reader.request(t, "GET", public, nil, 404)
	owner.request(t, "GET", private, nil, 200)
	input["cover"] = ""
	owner.request(t, "PUT", item, input, 200)
	owner.request(t, "GET", private, nil, 404)
}

type payload = map[string]any

type client struct {
	http *http.Client
	base string
}

func testAPI(t *testing.T) (*sql.DB, string) {
	t.Helper()
	db := openTestStore(t, testDSN(t))
	if err := createOwner(db, testPassword); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(newHandler(db, false))
	t.Cleanup(server.Close)
	return db, server.URL
}

func newClient(t *testing.T, base string) client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	cl := &http.Client{Jar: jar, Transport: &http.Transport{}, Timeout: time.Minute} // the 32 MiB test is slow under -race
	t.Cleanup(cl.CloseIdleConnections)
	return client{cl, base}
}

type response struct {
	body    string
	cookies []*http.Cookie
}

func (c client) request(t *testing.T, method, path string, data payload, code int, headers ...string) response {
	t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(method, c.base+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != code || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("%s %s: HTTP %d (want %d), cache %q, body %s", method, path, resp.StatusCode, code, resp.Header.Get("Cache-Control"), content)
	}
	return response{string(content), resp.Cookies()}
}

func (r response) equalsJSON(t *testing.T, expected any) {
	t.Helper()
	raw, err := json.Marshal(expected)
	if err != nil {
		t.Fatal(err)
	}
	var got, want any
	if err := json.Unmarshal([]byte(r.body), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	dropUpdatedAt(got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("mendapat %s, ingin %s", r.body, raw)
	}
}

// updated_at depends on the clock; TestArticleMetadata checks it.
func dropUpdatedAt(value any) {
	switch value := value.(type) {
	case []any:
		for _, item := range value {
			dropUpdatedAt(item)
		}
	case map[string]any:
		delete(value, "updated_at")
	}
}

// stored adds the metadata an article has when its writer sent none.
func stored(item payload, extra ...payload) payload {
	full := payload{"slug": slugify(item["title"].(string)), "summary": "", "tags": []string{}, "reading_minutes": 1}
	for _, part := range append([]payload{item}, extra...) {
		for key, value := range part {
			full[key] = value
		}
	}
	return full
}

func published() payload { return payload{"published_at": time.Now().Format(time.DateOnly)} }

func (c client) login(t *testing.T) *http.Cookie {
	t.Helper()
	resp := c.request(t, "POST", sessionPath, payload{"password": testPassword}, 204)
	if len(resp.cookies) != 1 {
		t.Fatalf("jumlah cookie = %d", len(resp.cookies))
	}
	return resp.cookies[0]
}

func TestOwnerSessions(t *testing.T) {
	db, base := testAPI(t)
	owner := newClient(t, base)
	other := newClient(t, base)
	resp := owner.request(t, "POST", sessionPath, payload{"password": "keliru"}, 401)
	if len(resp.cookies) != 0 {
		t.Fatal("login gagal menerbitkan cookie")
	}
	owner.request(t, "GET", ownerArticles, nil, 401)
	cookie := owner.login(t)
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Domain != "" || cookie.Path != "/api/owner" || cookie.MaxAge <= 0 {
		t.Fatalf("atribut cookie tidak sesuai: %v", cookie.Raw)
	}
	input := payload{"title": "Rahasia", "body_md": markdown}
	owner.request(t, "POST", ownerArticles, input, 201)
	owner.request(t, "GET", ownerArticles+"/1", nil, 200).equalsJSON(t, stored(payload{"id": 1, "title": "Rahasia", "body_md": markdown, "status": "draft"}))
	for _, token := range []string{"", sessionCookie + "=tidak-sah"} {
		for _, route := range []struct{ method, path string }{{"GET", ownerArticles}, {"GET", ownerArticles + "/1"}, {"POST", ownerArticles}, {"PUT", ownerArticles + "/1"}, {"DELETE", ownerArticles + "/1"}, {"DELETE", sessionPath}} {
			resp := other.request(t, route.method, route.path, payload{"title": "perubahan", "body_md": "isi lain"}, 401, "Cookie", token)
			if strings.Contains(resp.body, "Rahasia") || strings.Contains(resp.body, "pengantar") {
				t.Fatal("draf terlihat")
			}
		}
	}
	owner.request(t, "PUT", ownerArticles+"/1", input, 403, "Sec-Fetch-Site", "cross-site")
	owner.request(t, "GET", ownerArticles, nil, 200).equalsJSON(t, []payload{stored(payload{"id": 1, "title": "Rahasia", "status": "draft"})})
	owner.request(t, "DELETE", sessionPath, nil, 204)
	other.request(t, "GET", ownerArticles, nil, 401, "Cookie", cookie.Name+"="+cookie.Value)
	owner.request(t, "GET", ownerArticles, nil, 401)
	stored, err := readArticle(t.Context(), db, 1, false)
	if err != nil || stored.Body != markdown || stored.Status != "draft" {
		t.Fatalf("artikel berubah: %v %v", stored, err)
	}
}

func TestArticleValidation(t *testing.T) {
	_, base := testAPI(t)
	c := newClient(t, base)
	c.login(t)
	first := stored(payload{"id": 1, "title": "字", "body_md": markdown, "status": "draft"})
	c.request(t, "POST", ownerArticles, payload{"title": "  字  ", "body_md": markdown}, 201).equalsJSON(t, first)
	path := ownerArticles + "/1"
	for _, tc := range []struct {
		field string
		value any
	}{
		{"title", " \n\u00a0"}, {"title", strings.Repeat("字", 201)}, {"body_md", " \r\n\u3000"},
		{"status", "private"}, {"status", ""}, {"status", nil}, {"status", true},
	} {
		data := payload{"title": "Judul baru", "body_md": "Revisi", "status": "publish"}
		data[tc.field] = tc.value
		result := c.request(t, "PUT", path, data, 422)
		var issue struct{ Fields map[string]string }
		if err := json.Unmarshal([]byte(result.body), &issue); err != nil || issue.Fields[tc.field] == "" {
			t.Fatalf("validasi %s: %s", tc.field, result.body)
		}
		c.request(t, "GET", path, nil, 200).equalsJSON(t, first)
	}
	title := strings.Repeat("字", 200)
	c.request(t, "PUT", path, payload{"title": "\t" + title + " ", "body_md": "isi"}, 200).equalsJSON(t, stored(payload{"id": 1, "title": title, "body_md": "isi", "status": "draft"}))
	c.request(t, "PUT", ownerArticles+"/99", payload{"title": "x", "body_md": "y"}, 404)
	c.request(t, "GET", ownerArticles, nil, 200).equalsJSON(t, []payload{stored(payload{"id": 1, "title": title, "status": "draft"})})
}

func TestPublicationAndFailedCommit(t *testing.T) {
	db, base := testAPI(t)
	owner := newClient(t, base)
	owner.login(t)
	readers := []client{newClient(t, base), newClient(t, base)}
	input := payload{"title": "Awal", "body_md": markdown}
	owner.request(t, "POST", ownerArticles, input, 201)
	ownerPath, publicPath := ownerArticles+"/1", publicArticles+"/1"
	// A revised title keeps the slug and the first publication date.
	kept := published()
	kept["slug"] = "awal"
	check := func(title, body string, visible bool) {
		t.Helper()
		for _, reader := range readers {
			if visible {
				reader.request(t, "GET", publicArticles, nil, 200).equalsJSON(t, []payload{stored(payload{"id": 1, "title": title}, kept)})
				reader.request(t, "GET", publicPath, nil, 200).equalsJSON(t, stored(payload{"id": 1, "title": title, "body_md": body}, kept))
			} else {
				reader.request(t, "GET", publicArticles, nil, 200).equalsJSON(t, []payload{})
				draft := reader.request(t, "GET", publicPath, nil, 404)
				missing := reader.request(t, "GET", publicArticles+"/9999", nil, 404)
				if draft.body != missing.body || strings.Contains(draft.body, body) {
					t.Fatalf("404 mengungkap draf: %q", draft.body)
				}
			}
		}
	}
	check("Awal", markdown, false)
	input["status"] = "publish"
	owner.request(t, "PUT", ownerPath, input, 200)
	owner.request(t, "POST", ownerArticles, payload{"title": "Privat", "body_md": "Tersimpan"}, 201)
	owner.request(t, "GET", ownerArticles, nil, 200).equalsJSON(t, []payload{stored(payload{"id": 2, "title": "Privat", "status": "draft"}), stored(payload{"id": 1, "title": "Awal", "status": "publish"}, kept)})
	check("Awal", markdown, true)
	revision := markdown + "Revisi.\n"
	owner.request(t, "PUT", ownerPath, payload{"title": "Revisi", "body_md": revision}, 200).equalsJSON(t, stored(payload{"id": 1, "title": "Revisi", "body_md": revision, "status": "publish"}, kept))
	check("Revisi", revision, true)
	for _, route := range []struct{ method, path string }{{"POST", publicArticles}, {"PUT", publicPath}, {"DELETE", publicPath}} {
		readers[0].request(t, route.method, route.path, input, 405)
	}

	// The UPDATE succeeds inside the transaction, then its deferred FK causes
	// COMMIT itself to fail. Only this test's private schema has the trigger.
	execSQL(t, db, `CREATE TABLE deferred_probe(owner_id smallint REFERENCES owner(id) DEFERRABLE INITIALLY DEFERRED);
		CREATE FUNCTION fail_commit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN INSERT INTO deferred_probe VALUES (99); RETURN NULL; END $$;
		CREATE TRIGGER fail_commit AFTER UPDATE ON article FOR EACH ROW EXECUTE FUNCTION fail_commit()`)
	withdraw := payload{"title": "Ditarik", "body_md": "Revisi pribadi", "status": "draft"}
	owner.request(t, "PUT", ownerPath, withdraw, 500)
	check("Revisi", revision, true)
	owner.request(t, "GET", ownerPath, nil, 200).equalsJSON(t, stored(payload{"id": 1, "title": "Revisi", "body_md": revision, "status": "publish"}, kept))
	execSQL(t, db, "DROP TRIGGER fail_commit ON article")
	owner.request(t, "PUT", ownerPath, withdraw, 200)
	check("Ditarik", "Revisi pribadi", false)
	owner.request(t, "GET", ownerPath, nil, 200).equalsJSON(t, stored(payload{"id": 1, "title": "Ditarik", "body_md": "Revisi pribadi", "status": "draft"}, kept))
	var count int
	if err := db.QueryRow("SELECT count(*) FROM article").Scan(&count); err != nil || count != 2 {
		t.Fatalf("jumlah artikel = %d, err = %v", count, err)
	}
}
