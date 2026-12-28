package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPanelAndHealth(t *testing.T) {
	db := openTestStore(t, testDSN(t))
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
