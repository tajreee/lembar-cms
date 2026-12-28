package main

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const sessionLifetime = 12 * time.Hour
const sessionCookie = "cms_owner_session"

type sessions struct {
	mu     sync.Mutex
	tokens map[string]time.Time
}

func newSessions() sessions {
	return sessions{tokens: make(map[string]time.Time)}
}

func (s *sessions) issue(replace string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for token, expires := range s.tokens {
		if !now.Before(expires) {
			delete(s.tokens, token)
		}
	}
	delete(s.tokens, replace)
	token := rand.Text()
	s.tokens[token] = now.Add(sessionLifetime)
	return token
}

func (s *sessions) valid(token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Now().Before(s.tokens[token])
}

func (s *sessions) revoke(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tokens, token)
}

func tokenFrom(r *http.Request) string {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

func (a *api) owner(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.sessions.valid(tokenFrom(r)) {
			fail(w, 401, "Silakan masuk.")
			return
		}
		next(w, r)
	}
}

func (a *api) cookie(w http.ResponseWriter, r *http.Request, token string, age int) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/api/owner", MaxAge: age,
		HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: a.secureCookie || r.TLS != nil,
	})
}

func (a *api) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	var input struct {
		Password string `json:"password"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	address := clientAddress(r)
	if wait := a.logins.start(address, time.Now()); wait > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		fail(w, 429, fmt.Sprintf("Terlalu banyak percobaan masuk. Coba lagi dalam %d menit.", int(wait.Minutes())+1))
		return
	}
	var hash string
	err := a.db.QueryRowContext(r.Context(), "SELECT password_hash FROM owner WHERE id=1").Scan(&hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		storeError(w, err)
		return
	}
	if err != nil || len(input.Password) > 72 || bcrypt.CompareHashAndPassword([]byte(hash), []byte(input.Password)) != nil {
		fail(w, 401, "Sandi tidak sesuai.")
		return
	}
	a.logins.succeeded(address)
	token := a.sessions.issue(tokenFrom(r))
	a.cookie(w, r, token, int(sessionLifetime.Seconds()))
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) logout(w http.ResponseWriter, r *http.Request) {
	a.sessions.revoke(tokenFrom(r))
	a.cookie(w, r, "", -1)
	w.WriteHeader(http.StatusNoContent)
}
