package main

import (
	"context"
	"database/sql"
	"fmt"
)

// Metadata columns were added after the first release. ALTER TABLE serves both
// a new database and one created before these columns existed.
var articleColumns = []struct{ name, definition string }{
	{"slug", "TEXT CHECK (slug IS NULL OR length(slug) BETWEEN 1 AND 110)"},
	{"summary", "TEXT NOT NULL DEFAULT '' CHECK (length(summary) <= 300)"},
	{"tags", "TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(tags))"},
	{"published_at", "TEXT NOT NULL DEFAULT ''"},
	{"updated_at", "TEXT NOT NULL DEFAULT ''"},
	{"reading_minutes", "INTEGER NOT NULL DEFAULT 1"},
}

func migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, column := range articleColumns {
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pragma_table_info('article') WHERE name=?)", column.name).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			if _, err := tx.ExecContext(ctx, "ALTER TABLE article ADD COLUMN "+column.name+" "+column.definition); err != nil {
				return fmt.Errorf("kolom %s: %w", column.name, err)
			}
		}
	}
	if _, err := tx.ExecContext(ctx, "CREATE UNIQUE INDEX IF NOT EXISTS article_slug ON article(slug)"); err != nil {
		return err
	}
	if err := fillMissingSlugs(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

func fillMissingSlugs(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, "SELECT id,title,body_md FROM article WHERE slug IS NULL ORDER BY id")
	if err != nil {
		return err
	}
	defer rows.Close()
	var pending []article
	for rows.Next() {
		var a article
		if err := rows.Scan(&a.ID, &a.Title, &a.Body); err != nil {
			return err
		}
		pending = append(pending, a)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	for _, a := range pending {
		slug, err := freeSlug(ctx, tx, slugify(a.Title), a.ID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE article SET slug=?,reading_minutes=? WHERE id=?", slug, readingMinutes(a.Body), a.ID); err != nil {
			return err
		}
	}
	return nil
}
