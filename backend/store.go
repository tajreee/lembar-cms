package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
)

//go:embed schema.sql
var schema string

// writeLock is the advisory lock that lets one transaction write at a time.
const writeLock = 0x4c656d626172

// openStore connects and creates missing tables. An empty dsn reads the
// standard PGHOST, PGUSER, PGPASSWORD and PGDATABASE variables.
func openStore(dsn string) (*sql.DB, error) {
	if dsn == "" && os.Getenv("PGHOST") == "" {
		return nil, errors.New("isi CMS_DATABASE_URL atau PGHOST")
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	db := stdlib.OpenDB(*config)
	db.SetMaxOpenConns(10)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := createSchema(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("basis data: %w", err)
	}
	return db, nil
}

func createSchema(ctx context.Context, db *sql.DB) error {
	tx, err := beginWrite(ctx, db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	return tx.Commit()
}

// beginWrite waits for other writers, so a slug that was checked stays free
// until this transaction ends. Readers never wait.
func beginWrite(ctx context.Context, db *sql.DB) (*sql.Tx, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", int64(writeLock)); err != nil {
		tx.Rollback()
		return nil, err
	}
	return tx, nil
}

func createOwner(db *sql.DB, password string) error {
	if password == "" {
		return errors.New("sandi wajib diisi")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	result, err := db.Exec("INSERT INTO owner (id,password_hash) VALUES (1,$1) ON CONFLICT (id) DO NOTHING", string(hash))
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return errors.Join(errors.New("pemilik sudah ada, sandi lama tetap berlaku"), err)
	}
	return nil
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
	Author         string   `json:"author,omitempty"` // name of the AI token, for the owner only
	tokenID        int64
}

const articleFields = `id,slug,title,summary,tags::text,status,COALESCE(to_char(published_at,'YYYY-MM-DD'),''),updated_at,reading_minutes,
	EXISTS(SELECT 1 FROM article_cover WHERE article_id=article.id),
	COALESCE(token_id,0),COALESCE((SELECT name FROM api_token WHERE api_token.id=token_id),'')`

// scan reads articleFields, then any extra columns the query selected.
func (a *article) scan(row interface{ Scan(...any) error }, public bool, extra ...any) error {
	var tags string
	var updated time.Time
	var hasCover bool
	if err := row.Scan(append([]any{&a.ID, &a.Slug, &a.Title, &a.Summary, &tags, &a.Status,
		&a.PublishedAt, &updated, &a.ReadingMinutes, &hasCover, &a.tokenID, &a.Author}, extra...)...); err != nil {
		return err
	}
	a.UpdatedAt = updated.UTC().Format(time.RFC3339)
	if public {
		a.Status, a.Author = "", ""
	}
	if hasCover {
		a.Cover = coverURL(a.ID, public)
	}
	return json.Unmarshal([]byte(tags), &a.Tags)
}

func listArticles(ctx context.Context, db *sql.DB, public bool) ([]article, error) {
	query := "SELECT " + articleFields + " FROM article ORDER BY id DESC"
	if public {
		query = "SELECT " + articleFields + " FROM article WHERE status='publish' ORDER BY published_at DESC NULLS LAST, id DESC"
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
	query := "SELECT " + articleFields + ",body_md FROM article WHERE " + column + "=$1"
	if public {
		query += " AND status='publish'"
	}
	var a article
	err := a.scan(db.QueryRowContext(ctx, query, key), public, &a.Body)
	return a, err
}

func saveArticle(ctx context.Context, db *sql.DB, id int64, changes articleChanges) (article, error) {
	tx, err := beginWrite(ctx, db)
	if err != nil {
		return article{}, err
	}
	defer tx.Rollback()
	a, err := writeArticle(ctx, tx, id, changes)
	if err != nil {
		return article{}, err
	}
	return a, tx.Commit()
}

// writeArticle needs a transaction from beginWrite.
func writeArticle(ctx context.Context, tx *sql.Tx, id int64, changes articleChanges) (article, error) {
	slug, err := chooseSlug(ctx, tx, id, changes)
	if err != nil {
		return article{}, err
	}
	now := time.Now()
	minutes := readingMinutes(changes.Body)
	var row *sql.Row
	if id == 0 {
		row = tx.QueryRowContext(ctx, `INSERT INTO article(owner_id,title,body_md,status,slug,summary,tags,published_at,updated_at,reading_minutes,token_id)
			VALUES (1,$1,$2,COALESCE($3::text,'draft'),$4,COALESCE($5::text,''),COALESCE($6::text,'[]')::jsonb,NULLIF($7::text,'')::date,$8,$9,$10)
			RETURNING id`,
			changes.Title, changes.Body, changes.Status, slug, changes.Summary, changes.Tags, changes.PublishedAt, now, minutes, changes.tokenID)
	} else {
		row = tx.QueryRowContext(ctx, `UPDATE article SET title=$1,body_md=$2,status=COALESCE($3::text,status),slug=COALESCE($4::text,slug),
			summary=COALESCE($5::text,summary),tags=COALESCE($6::text::jsonb,tags),
			published_at=CASE WHEN $7::text IS NULL THEN published_at ELSE NULLIF($7::text,'')::date END,
			updated_at=$8,reading_minutes=$9
			WHERE id=$10 RETURNING id`,
			changes.Title, changes.Body, changes.Status, slug, changes.Summary, changes.Tags, changes.PublishedAt, now, minutes, id)
	}
	if err := row.Scan(&id); err != nil {
		return article{}, err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE article SET published_at=$1::text::date WHERE id=$2 AND status='publish' AND published_at IS NULL", now.Format(time.DateOnly), id); err != nil {
		return article{}, err
	}
	if changes.Cover != nil {
		if err := changes.Cover.save(ctx, tx, id); err != nil {
			return article{}, err
		}
	}
	return readArticle(ctx, tx, id, false)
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
	return db.QueryRowContext(ctx, "DELETE FROM article WHERE id=$1 RETURNING id", id).Scan(&id)
}
