package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
)

type api struct {
	db           *sql.DB
	sessions     sessions
	logins       loginLimit
	secureCookie bool
}

func newHandler(db *sql.DB, secure bool) http.Handler {
	a := &api{db: db, secureCookie: secure, sessions: newSessions(), logins: loginLimit{addresses: map[string]*attempts{}}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/owner/session", a.login)
	mux.HandleFunc("DELETE /api/owner/session", a.owner(a.logout))
	mux.HandleFunc("GET /api/owner/articles", a.owner(a.list(false)))
	mux.HandleFunc("POST /api/owner/articles", a.owner(a.save))
	mux.HandleFunc("GET /api/owner/articles/{id}", a.owner(a.detail))
	mux.HandleFunc("PUT /api/owner/articles/{id}", a.owner(a.save))
	mux.HandleFunc("DELETE /api/owner/articles/{id}", a.owner(a.remove))
	mux.HandleFunc("GET /api/owner/tokens", a.owner(a.tokens))
	mux.HandleFunc("POST /api/owner/tokens", a.owner(a.addToken))
	mux.HandleFunc("DELETE /api/owner/tokens/{id}", a.owner(a.removeToken))
	mux.HandleFunc("GET /api/articles", anyOrigin(a.list(true)))
	mux.HandleFunc("GET /api/articles/{id}", anyOrigin(a.publicDetail))
	mux.HandleFunc("GET /api/articles/{id}/cover", anyOrigin(a.cover(true)))
	mux.HandleFunc("GET /api/owner/articles/{id}/cover", a.owner(a.cover(false)))
	for path, allow := range map[string]string{
		"/api/owner/session":             "POST, DELETE",
		"/api/owner/articles":            "GET, HEAD, POST",
		"/api/owner/articles/{id}":       "GET, HEAD, PUT, DELETE",
		"/api/owner/tokens":              "GET, HEAD, POST",
		"/api/owner/tokens/{id}":         "DELETE",
		"/api/articles":                  "GET, HEAD",
		"/api/articles/{id}":             "GET, HEAD",
		"/api/articles/{id}/cover":       "GET, HEAD",
		"/api/owner/articles/{id}/cover": "GET, HEAD",
	} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Allow", allow)
			fail(w, 405, "Metode tidak didukung.")
		})
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fail(w, 404, "Tidak ditemukan.") })
	csrf := http.NewCrossOriginProtection()
	csrf.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fail(w, 403, "Asal permintaan tidak diizinkan.")
	}))
	handler := csrf.Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		handler.ServeHTTP(w, r)
	})
}

// Published articles are public and need no cookie, so any site may read them.
func anyOrigin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		next(w, r)
	}
}

func sendJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter, code int, message string) {
	sendJSON(w, code, map[string]string{"error": message})
}

func storeError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, 404, "Data tidak ditemukan.")
		return
	}
	log.Printf("PostgreSQL: %v", err)
	fail(w, 500, "Basis data tidak dapat memproses permintaan.")
}

func readJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "application/json" {
		fail(w, 415, "Kirim data sebagai application/json.")
		return false
	}
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	err := d.Decode(value)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		fail(w, 413, "Artikel terlalu besar. Kurangi jumlah atau ukuran gambar.")
		return false
	}
	if err != nil || d.Decode(new(json.RawMessage)) != io.EOF {
		fail(w, 400, "Data JSON tidak valid.")
		return false
	}
	return true
}
