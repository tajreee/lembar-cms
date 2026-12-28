package main

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"strings"
	"time"
)

// The diagram preview runs in a sandboxed frame that inherits this policy.
const panelPolicy = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; " +
	"font-src 'self'; connect-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// withPanel adds the AI tools, the health check and, when dir is set, the built Vue panel.
func withPanel(api http.Handler, db *sql.DB, dir string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.Handle("/mcp", newMCP(db))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		w.Header().Set("Cache-Control", "no-store")
		var ready int
		if err := db.QueryRowContext(ctx, "SELECT 1 FROM article LIMIT 1").Scan(&ready); err != nil && err != sql.ErrNoRows {
			fail(w, http.StatusServiceUnavailable, "Basis data tidak siap.")
			return
		}
		w.Write([]byte("ok\n"))
	})
	if dir == "" {
		return mux
	}
	files := http.FileServerFS(os.DirFS(dir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Metode tidak didukung.", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path != "/" && strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r) // no directory listings
			return
		}
		header := w.Header()
		header.Set("Content-Security-Policy", panelPolicy)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "same-origin")
		// Vite puts a content hash in the name of every file under assets/.
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			header.Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			header.Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
	return mux
}
