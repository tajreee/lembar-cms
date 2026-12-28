package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

type tools struct{ session *mcp.ClientSession }

func connect(t *testing.T, base, secret string) tools {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "uji", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{
		Endpoint: base + "/mcp", HTTPClient: &http.Client{Transport: bearer(secret)}, DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return tools{session}
}

// call returns the result, or the message of a refused call.
func (c tools) call(t *testing.T, name string, input payload, out any) string {
	t.Helper()
	result, err := c.session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: input})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	text := result.Content[0].(*mcp.TextContent).Text
	if result.IsError {
		return text
	}
	if err := json.Unmarshal([]byte(text), out); err != nil {
		t.Fatalf("%s: %v dari %s", name, err, text)
	}
	return ""
}

func newToken(t *testing.T, owner client, name string) (secret string) {
	t.Helper()
	var token apiToken
	if err := json.Unmarshal([]byte(owner.request(t, "POST", "/api/owner/tokens", payload{"name": name}, 201).body), &token); err != nil || token.Secret == "" {
		t.Fatalf("token = %+v, err = %v", token, err)
	}
	return token.Secret
}

func TestAssistantWritesOnlyItsDrafts(t *testing.T) {
	db := openTestStore(t, testDSN(t))
	if err := createOwner(db, testPassword); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(withPanel(newHandler(db, false), db, ""))
	defer server.Close()
	owner, reader := newClient(t, server.URL), newClient(t, server.URL)
	owner.login(t)
	owner.request(t, "POST", ownerArticles, payload{"title": "Milik pemilik", "body_md": "Isi", "status": "publish"}, 201)
	owner.request(t, "POST", ownerArticles, payload{"title": "Draf pemilik", "body_md": "Isi"}, 201)
	ai, other := connect(t, server.URL, newToken(t, owner, " AI  Penulis ")), connect(t, server.URL, newToken(t, owner, "AI lain"))

	listed, err := ai.session.ListTools(t.Context(), nil)
	if err != nil || len(listed.Tools) != 4 {
		t.Fatalf("alat = %+v, err = %v", listed, err)
	}
	for _, tool := range listed.Tools {
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint != (tool.Name == "list_articles" || tool.Name == "read_article") {
			t.Errorf("anotasi %s: %+v", tool.Name, tool.Annotations)
		}
	}

	var draft listedArticle
	input := payload{"title": "Dari AI", "body_md": markdown, "summary": "Singkat", "tags": []string{"Go"}}
	if refused := ai.call(t, "create_draft", input, &draft); refused != "" {
		t.Fatal(refused)
	}
	if draft.ID != 3 || draft.Slug != "dari-ai" || draft.Status != "draft" || !draft.Editable {
		t.Fatalf("draf = %+v", draft)
	}
	reader.request(t, "GET", publicArticles+"/3", nil, 404)
	var saved article
	path := ownerArticles + "/3"
	json.Unmarshal([]byte(owner.request(t, "GET", path, nil, 200).body), &saved)
	if saved.Author != "AI Penulis" || saved.Body != markdown {
		t.Fatalf("tersimpan = %+v", saved)
	}
	for _, bad := range []payload{{"title": "x", "body_md": " ", "summary": ""}, {"title": "x", "body_md": "y", "summary": "", "slug": "dari-ai"},
		{"title": "x", "body_md": "![g](gambar-tersimpan:1)", "summary": ""}} {
		if ai.call(t, "create_draft", bad, new(listedArticle)) == "" {
			t.Errorf("diterima: %v", bad)
		}
	}
	// A status is not part of the schema, so the call fails as a whole.
	input["status"] = "publish"
	if result, err := ai.session.CallTool(t.Context(), &mcp.CallToolParams{Name: "create_draft", Arguments: input}); err == nil && !result.IsError {
		t.Fatal("AI dapat mengirim status")
	}

	var list articleList
	ai.call(t, "list_articles", payload{}, &list)
	if len(list.Articles) != 3 || !list.Articles[0].Editable || list.Articles[1].Editable || list.Articles[2].Editable {
		t.Fatalf("daftar = %+v", list)
	}

	// The owner adds an image. The draft is then newer than what the AI read.
	image := "(data:image/png;base64," + strings.Repeat("A", 5000) + ")"
	db.Exec("UPDATE article SET updated_at=updated_at - interval '1 minute' WHERE id=3")
	owner.request(t, "PUT", path, payload{"title": "Dari AI", "body_md": "Awal\n\n![g]" + image}, 200)
	revision := payload{"id": 3, "updated_at": saved.UpdatedAt, "body_md": "Menimpa"}
	db.Exec("UPDATE article SET updated_at=updated_at + interval '1 minute' WHERE id=3")
	if refused := ai.call(t, "update_draft", revision, new(listedArticle)); !strings.Contains(refused, "berubah") {
		t.Fatalf("suntingan pemilik tertimpa: %q", refused)
	}
	var full fullArticle
	ai.call(t, "read_article", payload{"id": 3}, &full)
	if full.Body != "Awal\n\n![g](gambar-tersimpan:1)" {
		t.Fatalf("isi untuk AI = %q", full.Body)
	}
	revision["updated_at"], revision["body_md"] = full.UpdatedAt, "Baru\n\n![g](gambar-tersimpan:1)"
	if refused := other.call(t, "update_draft", revision, new(listedArticle)); !strings.Contains(refused, "koneksi ini") {
		t.Fatalf("token lain mengubah draf: %q", refused)
	}
	if refused := ai.call(t, "update_draft", revision, &draft); refused != "" {
		t.Fatal(refused)
	}
	json.Unmarshal([]byte(owner.request(t, "GET", path, nil, 200).body), &saved)
	if saved.Body != "Baru\n\n![g]"+image || saved.Title != "Dari AI" || saved.Summary != "Singkat" || saved.Author != "AI Penulis" {
		t.Fatalf("revisi = %.80q %+v", saved.Body, draft)
	}

	owner.request(t, "PUT", path, payload{"title": "Dari AI", "body_md": "Terbit", "status": "publish"}, 200)
	if body := reader.request(t, "GET", publicArticles+"/3", nil, 200).body; strings.Contains(body, "AI Penulis") {
		t.Fatalf("nama token terlihat publik: %s", body)
	}
	ai.call(t, "read_article", payload{"id": 3}, &full)
	for id, want := range map[int]string{3: "sudah terbit", 2: "koneksi ini", 99: "tidak ditemukan"} {
		if refused := ai.call(t, "update_draft", payload{"id": id, "updated_at": full.UpdatedAt, "body_md": "x"}, new(listedArticle)); !strings.Contains(refused, want) {
			t.Errorf("artikel %d: %q", id, refused)
		}
	}
}

func TestTokenAccess(t *testing.T) {
	db := openTestStore(t, testDSN(t))
	if err := createOwner(db, testPassword); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(withPanel(newHandler(db, false), db, ""))
	defer server.Close()
	owner, outsider := newClient(t, server.URL), newClient(t, server.URL)
	for _, method := range []string{"GET", "POST"} {
		outsider.request(t, method, "/api/owner/tokens", payload{"name": "x"}, 401)
	}
	owner.login(t)
	owner.request(t, "GET", "/api/owner/tokens", nil, 200).equalsJSON(t, []payload{})
	owner.request(t, "POST", "/api/owner/tokens", payload{"name": " "}, 422)
	owner.request(t, "POST", "/api/owner/tokens", payload{"name": strings.Repeat("a", 61)}, 422)
	secret := newToken(t, owner, "AI")
	var stored string
	if err := db.QueryRow("SELECT row_to_json(api_token)::text FROM api_token").Scan(&stored); err != nil || strings.Contains(stored, secret) {
		t.Fatalf("token tersimpan utuh: %s, err = %v", stored, err)
	}
	open := func(value string, code int) {
		t.Helper()
		r, _ := http.NewRequest("POST", server.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":
			{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"uji","version":"1"}}}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		r.Header.Set("Authorization", value)
		resp, err := owner.http.Do(r) // carries the owner's session, which must not help
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != code {
			t.Errorf("Authorization %q: HTTP %d, ingin %d", value, resp.StatusCode, code)
		}
	}
	for value, code := range map[string]int{"": 401, "Bearer": 401, "Bearer salah": 401, "Basic " + secret: 401, "Bearer " + secret: 200, "bearer " + secret: 200} {
		open(value, code)
	}
	outsider.request(t, "GET", ownerArticles, nil, 401, "Authorization", "Bearer "+secret)
	body := owner.request(t, "GET", "/api/owner/tokens", nil, 200).body
	if !strings.Contains(body, "last_used_at") || strings.Contains(body, secret) {
		t.Fatalf("daftar token: %s", body)
	}
	owner.request(t, "DELETE", "/api/owner/tokens/1", nil, 204)
	owner.request(t, "DELETE", "/api/owner/tokens/1", nil, 404)
	open("Bearer "+secret, 401)
	owner.request(t, "GET", "/api/owner/tokens", nil, 200).equalsJSON(t, []payload{})
}

func TestUpgradeFromFirstPostgresRelease(t *testing.T) {
	dsn := testDSN(t)
	db := openTestStore(t, dsn)
	if err := createOwner(db, testPassword); err != nil {
		t.Fatal(err)
	}
	if _, err := saveArticle(t.Context(), db, 0, articleChanges{Title: "Lama", Body: markdown}); err != nil {
		t.Fatal(err)
	}
	execSQL(t, db, "ALTER TABLE article DROP COLUMN token_id; DROP TABLE api_token")
	db.Close()
	got, err := readArticle(t.Context(), openTestStore(t, dsn), 1, false)
	if err != nil || got.Body != markdown || got.Author != "" {
		t.Fatalf("artikel lama: %+v, err = %v", got, err)
	}
}

func TestLoginLimit(t *testing.T) {
	_, base := testAPI(t)
	guesser, owner := newClient(t, base), newClient(t, base)
	guess := func(address string, code int) {
		t.Helper()
		guesser.request(t, "POST", sessionPath, payload{"password": "keliru"}, code, "X-Forwarded-For", address)
	}
	for range loginPerAddress {
		guess("9.9.9.9, 203.0.113.7", 401)
	}
	guess("203.0.113.7", 429)
	guess("8.8.8.8, 203.0.113.7", 429) // a forged first entry changes nothing
	owner.request(t, "POST", sessionPath, payload{"password": testPassword}, 429, "X-Forwarded-For", "203.0.113.7")
	owner.request(t, "POST", sessionPath, payload{"password": testPassword}, 204, "X-Forwarded-For", "203.0.113.8")

	now := time.Now()
	limit := loginLimit{addresses: map[string]*attempts{}}
	for i := range loginOverall {
		if limit.start(string(rune('a'+i)), now) != 0 {
			t.Fatalf("percobaan %d ditolak", i)
		}
	}
	if limit.start("baru", now) == 0 {
		t.Fatal("batas keseluruhan tidak berlaku")
	}
	if limit.start("baru", now.Add(loginWindow)) != 0 || len(limit.addresses) != 1 {
		t.Fatal("batas tidak berakhir")
	}
	limit.succeeded("baru")
	for range 20 { // successful sign-ins are not counted
		if limit.start("baru", now.Add(loginWindow)) != 0 {
			t.Fatal("login berhasil ikut dibatasi")
		}
		limit.succeeded("baru")
	}

	for want, header := range map[string]string{"2001:db8:1:2::/64": "2001:db8:1:2:3::4", "198.51.100.1": "::ffff:198.51.100.1", "127.0.0.1": "bukan alamat"} {
		r := httptest.NewRequest("POST", "/", nil)
		r.RemoteAddr = "127.0.0.1:1"
		r.Header.Set("X-Forwarded-For", header)
		if got := clientAddress(r); got != want {
			t.Errorf("alamat %q = %q, ingin %q", header, got, want)
		}
	}
	r := httptest.NewRequest("POST", "/", nil)
	r.RemoteAddr = "198.51.100.9:1"
	r.Header.Set("X-Forwarded-For", "10.0.0.1")
	if got := clientAddress(r); got != "198.51.100.9" {
		t.Errorf("header dari alamat publik dipercaya: %s", got)
	}
}
