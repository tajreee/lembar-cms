package main

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

func openStore(path string) (*sql.DB, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	uriPath := filepath.ToSlash(path)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath // Windows drive letter in a file URI
	}
	dsn := url.URL{Scheme: "file", Path: uriPath, RawQuery: "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func createOwner(db *sql.DB, password string) error {
	if password == "" {
		return fmt.Errorf("sandi wajib diisi")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = db.Exec("INSERT INTO owner (id,password_hash) VALUES (1,?)", string(hash))
	return err
}

type article struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body_md,omitempty"`
	Status string `json:"status,omitempty"`
	Cover  string `json:"cover,omitempty"`
}

func listArticles(ctx context.Context, db *sql.DB, public bool) ([]article, error) {
	query := "SELECT id,title,status,EXISTS(SELECT 1 FROM article_cover WHERE article_id=article.id) FROM article ORDER BY id DESC"
	if public {
		query = "SELECT id,title,'',0 FROM article WHERE status = 'publish' ORDER BY id DESC"
	}
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []article{}
	for rows.Next() {
		var a article
		var hasCover bool
		if err := rows.Scan(&a.ID, &a.Title, &a.Status, &hasCover); err != nil {
			return nil, err
		}
		if hasCover {
			a.Cover = coverURL(a.ID, public)
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

type articleReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readArticle(ctx context.Context, db articleReader, id int64, public bool) (article, error) {
	query := "SELECT id,title,body_md,status,EXISTS(SELECT 1 FROM article_cover WHERE article_id=article.id) FROM article WHERE id=?"
	if public {
		query += " AND status='publish'"
	}
	var a article
	var hasCover bool
	err := db.QueryRowContext(ctx, query, id).Scan(&a.ID, &a.Title, &a.Body, &a.Status, &hasCover)
	if public {
		a.Status = ""
	}
	if hasCover {
		a.Cover = coverURL(id, public)
	}
	return a, err
}

func saveArticle(ctx context.Context, db *sql.DB, id int64, changes articleChanges) (article, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return article{}, err
	}
	defer tx.Rollback()
	var row *sql.Row
	if id == 0 {
		row = tx.QueryRowContext(ctx, `INSERT INTO article(owner_id,title,body_md,status)
			VALUES (1,?,?,COALESCE(?,'draft')) RETURNING id`, changes.Title, changes.Body, changes.Status)
	} else {
		row = tx.QueryRowContext(ctx, `UPDATE article SET title=?,body_md=?,status=COALESCE(?,status)
			WHERE id=? RETURNING id`, changes.Title, changes.Body, changes.Status, id)
	}
	if err := row.Scan(&id); err != nil {
		return article{}, err
	}
	if changes.Cover != nil {
		if err := changes.Cover.save(ctx, tx, id); err != nil {
			return article{}, err
		}
	}
	a, err := readArticle(ctx, tx, id, false)
	if err != nil {
		return article{}, err
	}
	return a, tx.Commit()
}
