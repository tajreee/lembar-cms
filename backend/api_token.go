package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

// apiToken lets an AI assistant write drafts through /mcp. It never opens the
// owner routes. Only its hash is stored, so the secret is shown once.
type apiToken struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	Secret     string     `json:"token,omitempty"`
}

func hashToken(secret string) []byte {
	sum := sha256.Sum256([]byte(secret)) // 130 random bits need no slow hash
	return sum[:]
}

func createToken(ctx context.Context, db *sql.DB, name string) (apiToken, error) {
	token := apiToken{Name: name, Secret: "lembar_" + rand.Text()}
	err := db.QueryRowContext(ctx, "INSERT INTO api_token(name,token_hash) VALUES($1,$2) RETURNING id,created_at",
		name, hashToken(token.Secret)).Scan(&token.ID, &token.CreatedAt)
	return token, err
}

func listTokens(ctx context.Context, db *sql.DB) ([]apiToken, error) {
	rows, err := db.QueryContext(ctx, "SELECT id,name,created_at,last_used_at FROM api_token WHERE revoked_at IS NULL ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tokens := []apiToken{}
	for rows.Next() {
		var token apiToken
		if err := rows.Scan(&token.ID, &token.Name, &token.CreatedAt, &token.LastUsedAt); err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}
	return tokens, rows.Err()
}

// revokeToken keeps the row, so its articles still show who wrote them.
func revokeToken(ctx context.Context, db *sql.DB, id int64) error {
	return db.QueryRowContext(ctx, "UPDATE api_token SET revoked_at=now() WHERE id=$1 AND revoked_at IS NULL RETURNING id", id).Scan(&id)
}

// useToken returns the ID of an active token, or sql.ErrNoRows.
func useToken(ctx context.Context, db *sql.DB, secret string) (int64, error) {
	var id int64
	err := db.QueryRowContext(ctx, "UPDATE api_token SET last_used_at=now() WHERE token_hash=$1 AND revoked_at IS NULL RETURNING id", hashToken(secret)).Scan(&id)
	return id, err
}

func (a *api) tokens(w http.ResponseWriter, r *http.Request) {
	tokens, err := listTokens(r.Context(), a.db)
	if err != nil {
		storeError(w, err)
		return
	}
	sendJSON(w, 200, tokens)
}

func (a *api) addToken(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	var input struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	name := strings.Join(strings.Fields(input.Name), " ")
	if n := utf8.RuneCountInString(name); n < 1 || n > 60 || strings.ContainsRune(name, 0) {
		sendJSON(w, 422, map[string]any{"error": "Periksa nama token.", "fields": map[string]string{"name": "Nama harus memuat 1–60 karakter."}})
		return
	}
	token, err := createToken(r.Context(), a.db, name)
	if err != nil {
		storeError(w, err)
		return
	}
	sendJSON(w, 201, token)
}

func (a *api) removeToken(w http.ResponseWriter, r *http.Request) {
	id, ok := articleID(w, r)
	if !ok {
		return
	}
	if err := revokeToken(r.Context(), a.db, id); err != nil {
		storeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
