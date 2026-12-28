package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSlugAndReadingTime(t *testing.T) {
	for title, want := range map[string]string{
		"Membangun REST API dengan Go!": "membangun-rest-api-dengan-go",
		"  Next.js: tips & jebakan ":    "next-js-tips-jebakan",
		"字":                             "artikel",
		"2026":                          "artikel-2026",
	} {
		if got := slugify(title); got != want || !validSlug(got) {
			t.Errorf("slugify(%q) = %q, ingin %q", title, got, want)
		}
	}
	if got := slugify(strings.Repeat("panjang ", 40)); !validSlug(got) || strings.HasSuffix(got, "-") {
		t.Errorf("slug panjang = %q", got)
	}
	image := "![g](data:image/png;base64," + strings.Repeat("A ", 5000) + ")"
	for body, want := range map[string]int{"satu": 1, strings.Repeat("kata ", 200): 1, strings.Repeat("kata ", 201): 2, image: 1} {
		if got := readingMinutes(body); got != want {
			t.Errorf("waktu baca = %d, ingin %d", got, want)
		}
	}
}

func TestArticleMetadata(t *testing.T) {
	_, base := testAPI(t)
	owner, reader := newClient(t, base), newClient(t, base)
	owner.login(t)
	path := ownerArticles + "/1"
	input := payload{"title": "Go", "body_md": "Isi", "slug": "belajar-go", "summary": " Ringkas\n saja ",
		"tags": []string{" Go ", "go", "REST  API", ""}, "published_at": "2026-06-10", "status": "publish"}
	want := payload{"id": 1, "title": "Go", "slug": "belajar-go", "summary": "Ringkas saja", "tags": []string{"Go", "REST API"},
		"published_at": "2026-06-10", "reading_minutes": 1}
	created := owner.request(t, "POST", ownerArticles, input, 201)
	var saved struct {
		UpdatedAt time.Time `json:"updated_at"`
	}
	if err := json.Unmarshal([]byte(created.body), &saved); err != nil || time.Since(saved.UpdatedAt).Abs() > time.Minute {
		t.Fatalf("updated_at = %v, err = %v", saved.UpdatedAt, err)
	}
	reader.request(t, "GET", publicArticles, nil, 200).equalsJSON(t, []payload{want})
	want["body_md"] = "Isi"
	reader.request(t, "GET", publicArticles+"/belajar-go", nil, 200).equalsJSON(t, want)
	reader.request(t, "GET", publicArticles+"/1", nil, 200).equalsJSON(t, want)

	for field, value := range map[string]any{
		"slug": "Tidak Sah", "summary": strings.Repeat("字", 301), "published_at": "10/06/2026",
		"tags": []string{strings.Repeat("a", 41)},
	} {
		bad := payload{"title": "Go", "body_md": "Isi", field: value}
		if body := owner.request(t, "PUT", path, bad, 422).body; !strings.Contains(body, `"`+field+`"`) {
			t.Errorf("validasi %s: %s", field, body)
		}
	}
	owner.request(t, "PUT", path, payload{"title": "Go", "body_md": "Isi", "slug": "123"}, 422)

	// Omitted metadata survives, an explicit empty value clears it.
	owner.request(t, "PUT", path, payload{"title": "Judul lain", "body_md": "Isi", "tags": []string{}}, 200)
	want["title"], want["tags"] = "Judul lain", []string{}
	reader.request(t, "GET", publicArticles+"/belajar-go", nil, 200).equalsJSON(t, want)

	// A generated slug avoids collisions; a chosen one reports them.
	owner.request(t, "POST", ownerArticles, payload{"title": "Belajar Go", "body_md": "Draf"}, 201).equalsJSON(t,
		stored(payload{"id": 2, "title": "Belajar Go", "body_md": "Draf", "status": "draft", "slug": "belajar-go-2"}))
	taken := owner.request(t, "PUT", ownerArticles+"/2", payload{"title": "Belajar Go", "body_md": "Ubah", "slug": "belajar-go"}, 422)
	if !strings.Contains(taken.body, `"slug"`) {
		t.Fatalf("slug ganda: %s", taken.body)
	}
	draft := reader.request(t, "GET", publicArticles+"/belajar-go-2", nil, 404)
	if missing := reader.request(t, "GET", publicArticles+"/tidak-ada", nil, 404); draft.body != missing.body {
		t.Fatal("404 mengungkap slug draf")
	}
	owner.request(t, "PUT", ownerArticles+"/2", payload{"title": "Belajar Go", "body_md": "Draf", "published_at": "2026-07-01", "status": "publish"}, 200)
	var list []article
	if err := json.Unmarshal([]byte(reader.request(t, "GET", publicArticles, nil, 200).body), &list); err != nil || len(list) != 2 || list[0].ID != 2 {
		t.Fatalf("urutan tanggal terbit: %+v, err = %v", list, err)
	}
}

func TestPublicReadsAllowOtherOrigins(t *testing.T) {
	_, base := testAPI(t)
	for path, want := range map[string]string{publicArticles: "*", publicArticles + "/1": "*", ownerArticles: ""} {
		req, _ := http.NewRequest("GET", base+path, nil)
		req.Header.Set("Origin", "https://portofolio.example")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != want {
			t.Errorf("%s: Access-Control-Allow-Origin = %q, ingin %q", path, got, want)
		}
	}
}

func TestDeleteArticle(t *testing.T) {
	_, base := testAPI(t)
	owner, reader := newClient(t, base), newClient(t, base)
	owner.login(t)
	const png = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+a2ioAAAAASUVORK5CYII="
	owner.request(t, "POST", ownerArticles, payload{"title": "Hapus", "body_md": "Isi", "status": "publish", "cover": png}, 201)
	reader.request(t, "DELETE", ownerArticles+"/1", nil, 401)
	owner.request(t, "DELETE", ownerArticles+"/1", nil, 403, "Sec-Fetch-Site", "cross-site")
	reader.request(t, "GET", publicArticles+"/hapus", nil, 200)
	owner.request(t, "DELETE", ownerArticles+"/1", nil, 204)
	owner.request(t, "DELETE", ownerArticles+"/1", nil, 404)
	reader.request(t, "GET", publicArticles+"/hapus", nil, 404)
	reader.request(t, "GET", publicArticles+"/1/cover", nil, 404)
	// The slug is free again, but the ID is not.
	owner.request(t, "POST", ownerArticles, payload{"title": "Hapus", "body_md": "Baru"}, 201).equalsJSON(t,
		stored(payload{"id": 2, "title": "Hapus", "body_md": "Baru", "status": "draft"}))
}

func TestOversizedArticle(t *testing.T) {
	_, base := testAPI(t)
	owner := newClient(t, base)
	owner.login(t)
	owner.request(t, "POST", ownerArticles, payload{"title": "Besar", "body_md": strings.Repeat("a", maxArticleBytes)}, 413)
	owner.request(t, "GET", ownerArticles, nil, 200).equalsJSON(t, []payload{})
}

func TestMigrateFirstRelease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lama.sqlite")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	execSQL(t, old, `CREATE TABLE owner (id INTEGER PRIMARY KEY, password_hash TEXT NOT NULL) STRICT;
		CREATE TABLE article (id INTEGER PRIMARY KEY, owner_id INTEGER NOT NULL REFERENCES owner(id), title TEXT NOT NULL,
			body_md TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'draft') STRICT;
		INSERT INTO owner VALUES (1,'hash');`)
	execSQL(t, old, "INSERT INTO article VALUES (3,1,'Sama',?,'publish'),(7,1,'Sama',?,'draft')", markdown, markdown)
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second open must change nothing
		db := openTestStore(t, path)
		for id, want := range map[int64]article{3: {Slug: "sama", Status: "publish"}, 7: {Slug: "sama-2", Status: "draft"}} {
			got, err := readArticle(t.Context(), db, id, false)
			if err != nil || got.Slug != want.Slug || got.Status != want.Status || got.Body != markdown || got.PublishedAt != "" {
				t.Fatalf("artikel %d: %+v, err = %v", id, got, err)
			}
		}
		db.Close()
	}
}
