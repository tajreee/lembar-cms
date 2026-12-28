package main

import (
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"modernc.org/sqlite"
)

const testPassword = "sandi untuk pengujian"
const markdown = "  pengantar\r\n\r\n```go\r\n\tprintln(1)\r\n```\r\n\n```mermaid\nflowchart TD\n  A --> B\n```\n"

func openTestStore(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func execSQL(t *testing.T, db *sql.DB, query string, args ...any) sql.Result {
	t.Helper()
	result, err := db.Exec(query, args...)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestStoreConstraintsAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "uji #1", "artikel.sqlite")
	db := openTestStore(t, path)
	if err := createOwner(db, testPassword); err != nil {
		t.Fatal(err)
	}
	if err := createOwner(db, "pemilik kedua"); err == nil {
		t.Fatal("inisialisasi ulang berhasil")
	}
	var hash string
	if err := db.QueryRow("SELECT password_hash FROM owner").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if hash == testPassword || bcrypt.CompareHashAndPassword([]byte(hash), []byte(testPassword)) != nil {
		t.Fatal("hash pemilik tidak valid")
	}

	// Hold both connections at once to exercise per-connection PRAGMA setup.
	t.Run("foreign key pada setiap koneksi", func(t *testing.T) {
		for i := 0; i < 2; i++ {
			conn, err := db.Conn(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			var fk int
			if err := conn.QueryRowContext(t.Context(), "PRAGMA foreign_keys").Scan(&fk); err != nil || fk != 1 {
				t.Fatalf("foreign_keys = %d, err = %v", fk, err)
			}
		}
	})
	insert := "INSERT INTO article(owner_id,title,body_md) VALUES(?,?,?)"
	result := execSQL(t, db, insert, 1, "Judul", markdown)
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, query string
		args        []any
	}{
		{"pemilik kedua", "INSERT INTO owner VALUES(2,'hash')", nil},
		{"hash kosong", "UPDATE owner SET password_hash=''", nil},
		{"hash null", "UPDATE owner SET password_hash=NULL", nil},
		{"pemilik hilang", insert, []any{2, "Judul", "Teks"}},
		{"pemilik null", insert, []any{nil, "Judul", "Teks"}},
		{"hapus pemilik", "DELETE FROM owner", nil},
		{"judul panjang", insert, []any{1, strings.Repeat("界", 201), "Teks"}},
		{"judul kosong", insert, []any{1, " \t\n", "Teks"}},
		{"judul null", insert, []any{1, nil, "Teks"}},
		{"isi kosong", insert, []any{1, "Judul", "\t\n\u3000"}},
		{"isi null", insert, []any{1, "Judul", nil}},
		{"status asing", "UPDATE article SET status='private'", nil},
		{"status null", "UPDATE article SET status=NULL", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := db.Exec(tc.query, tc.args...)
			var constraint *sqlite.Error
			if !errors.As(err, &constraint) || constraint.Code()&255 != 19 {
				t.Fatalf("mengharapkan SQLITE_CONSTRAINT, mendapat %v", err)
			}
		})
	}
	// Reopening gives the row inserted without a slug its generated one.
	want := article{ID: id, Slug: "judul", Title: "Judul", Tags: []string{}, Body: markdown, Status: "draft", ReadingMinutes: 1}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := openTestStore(t, path)
	got, err := readArticle(t.Context(), reopened, id, false)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("buka kembali: %+v, err = %v", got, err)
	}
}
