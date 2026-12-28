package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	dsn := url.URL{Scheme: "file", Path: uriPath, RawQuery: "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	if err := migrate(context.Background(), db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrasi: %w", err)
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
	ID             int64    `json:"id"`
	Slug           string   `json:"slug"`
	Title          string   `json:"title"`
	Summary        string   `json:"summary"`
	Tags           []string `json:"tags"`
	Body           string   `json:"body_md,omitempty"`
	Status         string   `json:"status,omitempty"`
	Cover          string   `json:"cover,omitempty"`
	PublishedAt    string   `json:"published_at,omitempty"`
	UpdatedAt      string   `json:"updated_at,omitempty"`
	ReadingMinutes int      `json:"reading_minutes"`
}

const articleFields = `id,COALESCE(slug,''),title,summary,tags,status,published_at,updated_at,reading_minutes,
	EXISTS(SELECT 1 FROM article_cover WHERE article_id=article.id)`

// scan reads articleFields, then any extra columns the query selected.
func (a *article) scan(row interface{ Scan(...any) error }, public bool, extra ...any) error {
	var tags string
	var hasCover bool
	if err := row.Scan(append([]any{&a.ID, &a.Slug, &a.Title, &a.Summary, &tags, &a.Status,
		&a.PublishedAt, &a.UpdatedAt, &a.ReadingMinutes, &hasCover}, extra...)...); err != nil {
		return err
	}
	if public {
		a.Status = ""
	}
	if hasCover {
		a.Cover = coverURL(a.ID, public)
	}
	return json.Unmarshal([]byte(tags), &a.Tags)
}

func listArticles(ctx context.Context, db *sql.DB, public bool) ([]article, error) {
	query := "SELECT " + articleFields + " FROM article ORDER BY id DESC"
	if public {
		query = "SELECT " + articleFields + " FROM article WHERE status='publish' ORDER BY published_at DESC, id DESC"
	}
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []article{}
	for rows.Next() {
		var a article
		if err := a.scan(rows, public); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

type articleReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readArticle(ctx context.Context, db articleReader, id int64, public bool) (article, error) {
	return findArticle(ctx, db, "id", id, public)
}

func findArticle(ctx context.Context, db articleReader, column string, key any, public bool) (article, error) {
	query := "SELECT " + articleFields + ",body_md FROM article WHERE " + column + "=?"
	if public {
		query += " AND status='publish'"
	}
	var a article
	err := a.scan(db.QueryRowContext(ctx, query, key), public, &a.Body)
	return a, err
}

func saveArticle(ctx context.Context, db *sql.DB, id int64, changes articleChanges) (article, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return article{}, err
	}
	defer tx.Rollback()
	slug, err := chooseSlug(ctx, tx, id, changes)
	if err != nil {
		return article{}, err
	}
	now := time.Now()
	today, updated := now.Format(time.DateOnly), now.UTC().Format(time.RFC3339)
	minutes := readingMinutes(changes.Body)
	var row *sql.Row
	if id == 0 {
		// Consumers may keep an ID, so the ID of a deleted article is never reused.
		row = tx.QueryRowContext(ctx, `INSERT INTO article(id,owner_id,title,body_md,status,slug,summary,tags,published_at,updated_at,reading_minutes)
			VALUES ((SELECT COALESCE(MAX(id),0)+1 FROM (SELECT id FROM article UNION ALL SELECT id FROM deleted_article)),
			1,?,?,COALESCE(?,'draft'),?,COALESCE(?,''),COALESCE(?,'[]'),COALESCE(?,''),?,?) RETURNING id`,
			changes.Title, changes.Body, changes.Status, slug, changes.Summary, changes.Tags, changes.PublishedAt, updated, minutes)
	} else {
		row = tx.QueryRowContext(ctx, `UPDATE article SET title=?,body_md=?,status=COALESCE(?,status),slug=COALESCE(?,slug),
			summary=COALESCE(?,summary),tags=COALESCE(?,tags),published_at=COALESCE(?,published_at),updated_at=?,reading_minutes=?
			WHERE id=? RETURNING id`,
			changes.Title, changes.Body, changes.Status, slug, changes.Summary, changes.Tags, changes.PublishedAt, updated, minutes, id)
	}
	if err := row.Scan(&id); err != nil {
		return article{}, err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE article SET published_at=? WHERE id=? AND status='publish' AND published_at=''", today, id); err != nil {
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

// chooseSlug returns nil to keep the stored slug.
func chooseSlug(ctx context.Context, tx *sql.Tx, id int64, changes articleChanges) (*string, error) {
	if changes.Slug == nil && id != 0 {
		return nil, nil
	}
	if changes.Slug == nil || *changes.Slug == "" {
		slug, err := freeSlug(ctx, tx, slugify(changes.Title), id)
		return &slug, err
	}
	taken, err := slugTaken(ctx, tx, *changes.Slug, id)
	if err == nil && taken {
		err = errSlugTaken
	}
	return changes.Slug, err
}

func deleteArticle(ctx context.Context, db *sql.DB, id int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := tx.QueryRowContext(ctx, "DELETE FROM article WHERE id=? RETURNING id", id).Scan(&id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO deleted_article(id) VALUES(?)", id); err != nil {
		return err
	}
	return tx.Commit()
}
