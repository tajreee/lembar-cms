package main

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
)

// Images live inside the Markdown, so an article can be much larger than its text.
const maxArticleBytes = 32 << 20

func (a *api) list(public bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := listArticles(r.Context(), a.db, public)
		if err != nil {
			storeError(w, err)
			return
		}
		sendJSON(w, 200, items)
	}
}

func articleID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		storeError(w, sql.ErrNoRows)
		return 0, false
	}
	return id, true
}

func (a *api) detail(w http.ResponseWriter, r *http.Request) {
	id, ok := articleID(w, r)
	if !ok {
		return
	}
	item, err := readArticle(r.Context(), a.db, id, false)
	if err != nil {
		storeError(w, err)
		return
	}
	sendJSON(w, 200, item)
}

// publicDetail accepts an ID or a slug. A slug always contains a letter.
func (a *api) publicDetail(w http.ResponseWriter, r *http.Request) {
	var column, key = "slug", any(r.PathValue("id"))
	if id, err := strconv.ParseInt(r.PathValue("id"), 10, 64); err == nil {
		column, key = "id", id
	} else if !slugPattern.MatchString(r.PathValue("id")) {
		storeError(w, sql.ErrNoRows)
		return
	}
	item, err := findArticle(r.Context(), a.db, column, key, true)
	if err != nil {
		storeError(w, err)
		return
	}
	sendJSON(w, 200, item)
}

func (a *api) remove(w http.ResponseWriter, r *http.Request) {
	id, ok := articleID(w, r)
	if !ok {
		return
	}
	if err := deleteArticle(r.Context(), a.db, id); err != nil {
		storeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) save(w http.ResponseWriter, r *http.Request) {
	var id int64
	if r.Method == http.MethodPut {
		var ok bool
		id, ok = articleID(w, r)
		if !ok {
			return
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxArticleBytes)
	var input articleInput
	if !readJSON(w, r, &input) {
		return
	}
	changes, fields := input.validate()
	if len(fields) != 0 {
		sendJSON(w, 422, map[string]any{"error": "Periksa kolom artikel.", "fields": fields})
		return
	}
	item, err := saveArticle(r.Context(), a.db, id, changes)
	if errors.Is(err, errSlugTaken) {
		sendJSON(w, 422, map[string]any{"error": "Periksa kolom artikel.", "fields": map[string]string{"slug": "Slug ini sudah dipakai artikel lain."}})
		return
	}
	if err != nil {
		storeError(w, err)
		return
	}
	if id == 0 {
		w.Header().Set("Location", "/api/owner/articles/"+strconv.FormatInt(item.ID, 10))
		sendJSON(w, 201, item)
		return
	}
	sendJSON(w, 200, item)
}
