package main

import (
	"database/sql"
	"net/http"
	"strconv"
)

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

func (a *api) detail(public bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := articleID(w, r)
		if !ok {
			return
		}
		item, err := readArticle(r.Context(), a.db, id, public)
		if err != nil {
			storeError(w, err)
			return
		}
		sendJSON(w, 200, item)
	}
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
