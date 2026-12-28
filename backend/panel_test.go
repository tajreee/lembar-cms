package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPanelAndHealth(t *testing.T) {
	db := openTestStore(t, filepath.Join(t.TempDir(), "test.sqlite"))
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"index.html": "<title>Lembar</title>", "assets/app-1a2b3c.js": "1"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(withPanel(newHandler(db, false), db, dir))
	defer server.Close()
	for _, tc := range []struct {
		path, cache, body string
		code              int
	}{
		{"/healthz", "no-store", "ok", 200},
		{"/", "no-cache", "Lembar", 200},
		{"/assets/app-1a2b3c.js", "immutable", "1", 200},
		{"/assets/", "", "", 404},
		{"/tidak-ada", "", "", 404},
		{"/api/articles", "no-store", "[]", 200},
		{"/api/tidak-ada", "no-store", "Tidak ditemukan", 404},
	} {
		resp, err := http.Get(server.URL + tc.path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != tc.code || !strings.Contains(string(body), tc.body) || !strings.Contains(resp.Header.Get("Cache-Control"), tc.cache) {
			t.Errorf("%s: HTTP %d, cache %q, isi %q", tc.path, resp.StatusCode, resp.Header.Get("Cache-Control"), body)
		}
		if tc.path == "/" && !strings.Contains(resp.Header.Get("Content-Security-Policy"), "script-src 'self'") {
			t.Error("panel tanpa Content-Security-Policy")
		}
	}
	db.Close()
	resp, err := http.Get(server.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("healthz tanpa basis data: HTTP %d", resp.StatusCode)
	}
}

func TestBackup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cms.sqlite")
	db := openTestStore(t, path)
	if err := createOwner(db, testPassword); err != nil {
		t.Fatal(err)
	}
	if _, err := saveArticle(t.Context(), db, 0, articleChanges{Title: "Cadangan", Body: markdown}); err != nil {
		t.Fatal(err)
	}
	var last string
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range keptBackups + 2 {
		var err error
		if last, err = backup(db, path, start.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	kept, _ := filepath.Glob(filepath.Join(filepath.Dir(last), "*"))
	if len(kept) != keptBackups || kept[len(kept)-1] != last {
		t.Fatalf("cadangan tersisa: %v", kept)
	}
	restored, err := readArticle(t.Context(), openTestStore(t, last), 1, false)
	if err != nil || restored.Body != markdown {
		t.Fatalf("isi cadangan: %+v, err = %v", restored, err)
	}
}
