package main

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

const testPassword = "sandi untuk pengujian"
const markdown = "  pengantar\r\n\r\n```go\r\n\tprintln(1)\r\n```\r\n\n```mermaid\nflowchart TD\n  A --> B\n```\n"

// testDSN returns a connection string for a new, empty schema. The schema is
// removed when the test ends.
func testDSN(t *testing.T) string {
	t.Helper()
	server := os.Getenv("CMS_TEST_DATABASE_URL")
	if server == "" {
		t.Fatal("isi CMS_TEST_DATABASE_URL dengan basis data PostgreSQL untuk uji, lihat backend/README.md")
	}
	dsn, err := url.Parse(server)
	if err != nil {
		t.Fatal("CMS_TEST_DATABASE_URL harus berupa URL")
	}
	admin, err := sql.Open("pgx", server)
	if err != nil {
		t.Fatal(err)
	}
	name := "uji_" + strings.ToLower(rand.Text())
	execSQL(t, admin, "CREATE SCHEMA "+name)
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP SCHEMA " + name + " CASCADE"); err != nil {
			t.Error(err)
		}
		admin.Close()
	})
	query := dsn.Query()
	query.Set("search_path", name)
	dsn.RawQuery = query.Encode()
	return dsn.String()
}

func openTestStore(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	db, err := openStore(dsn)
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
	dsn := testDSN(t)
	db := openTestStore(t, dsn)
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

	insert := "INSERT INTO article(owner_id,title,body_md,slug) VALUES($1,$2,$3,gen_random_uuid()::text)"
	saved, err := saveArticle(t.Context(), db, 0, articleChanges{Title: "Judul", Body: markdown})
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
		{"slug ganda", "INSERT INTO article(owner_id,title,body_md,slug) VALUES(1,'Judul','Teks','judul')", nil},
		{"status null", "UPDATE article SET status=NULL", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := db.Exec(tc.query, tc.args...)
			var constraint *pgconn.PgError
			if !errors.As(err, &constraint) || !strings.HasPrefix(constraint.Code, "23") {
				t.Fatalf("mengharapkan pelanggaran constraint, mendapat %v", err)
			}
		})
	}
	if saved.ID != 1 || saved.Slug != "judul" || saved.Body != markdown || saved.Status != "draft" || saved.PublishedAt != "" {
		t.Fatalf("artikel tersimpan: %+v", saved)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := readArticle(t.Context(), openTestStore(t, dsn), saved.ID, false)
	if err != nil || !reflect.DeepEqual(got, saved) {
		t.Fatalf("buka kembali: %+v, err = %v", got, err)
	}
}

func TestSimultaneousStartsAndSaves(t *testing.T) {
	const writers = 8
	dsn := testDSN(t)
	var group sync.WaitGroup
	stores, slugs, failures := make([]*sql.DB, writers), make([]string, writers), make([]error, writers)
	for i := range writers {
		group.Go(func() { stores[i], failures[i] = openStore(dsn) })
	}
	group.Wait()
	for i, err := range failures {
		if err != nil {
			t.Fatal(err)
		}
		defer stores[i].Close()
	}
	if err := createOwner(stores[0], testPassword); err != nil {
		t.Fatal(err)
	}
	for i := range writers {
		group.Go(func() {
			var saved article
			saved, failures[i] = saveArticle(t.Context(), stores[i], 0, articleChanges{Title: "Sama", Body: "Isi"})
			slugs[i] = saved.Slug
		})
	}
	group.Wait()
	seen := map[string]bool{}
	for i, slug := range slugs {
		if failures[i] != nil || seen[slug] {
			t.Fatalf("slug = %v, err = %v", slugs, failures[i])
		}
		seen[slug] = true
	}
}
