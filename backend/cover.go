package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
)

type coverImage struct {
	mime string
	data []byte
}

func parseCover(value string) (*coverImage, bool) {
	if value == "" {
		return &coverImage{}, true
	}
	header, encoded, ok := strings.Cut(value, ",")
	if !ok || len(encoded) > base64.StdEncoding.EncodedLen(2<<20) {
		return nil, false
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) == 0 || len(data) > 2<<20 {
		return nil, false
	}
	mime := http.DetectContentType(data)
	switch mime {
	case "image/jpeg", "image/png", "image/webp":
		if header == "data:"+mime+";base64" {
			return &coverImage{mime, data}, true
		}
	}
	return nil, false
}

func (c *coverImage) save(ctx context.Context, tx *sql.Tx, id int64) error {
	if len(c.data) == 0 {
		_, err := tx.ExecContext(ctx, "DELETE FROM article_cover WHERE article_id=$1", id)
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO article_cover(article_id,mime,image) VALUES($1,$2,$3)
		ON CONFLICT(article_id) DO UPDATE SET mime=excluded.mime,image=excluded.image`, id, c.mime, c.data)
	return err
}

func coverURL(id int64, public bool) string {
	root := "/api/owner/articles/"
	if public {
		root = "/api/articles/"
	}
	return root + strconv.FormatInt(id, 10) + "/cover"
}

func (a *api) cover(public bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := articleID(w, r)
		if !ok {
			return
		}
		query := "SELECT mime,image FROM article_cover JOIN article ON article.id=article_id WHERE article_id=$1"
		if public {
			query += " AND status='publish'"
		}
		var c coverImage
		if err := a.db.QueryRowContext(r.Context(), query, id).Scan(&c.mime, &c.data); err != nil {
			storeError(w, err)
			return
		}
		w.Header().Set("Content-Type", c.mime)
		w.Header().Set("Content-Length", strconv.Itoa(len(c.data)))
		w.Write(c.data)
	}
}
