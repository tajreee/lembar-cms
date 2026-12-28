package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const writingGuide = `Lembar adalah CMS pribadi untuk artikel di situs portofolio pemiliknya. Anda menulis draf; hanya pemilik yang dapat menerbitkan atau menghapus artikel.

Sebelum menulis:
- Panggil list_articles agar tidak mengulang topik, lalu read_article untuk dua atau tiga artikel terbit agar bahasa, nada, dan panjangnya sejalan. Jika belum ada artikel, tulis dalam bahasa Indonesia yang lugas.
- Tulisan terbit atas nama pemilik. Jangan mengarang pengalaman, proyek, angka, atau kutipan. Tandai bagian yang perlu diisi pemilik dengan [ISI: penjelasan].

Format body_md adalah Markdown:
- Jangan ulangi judul di awal isi. Mulai bagian dengan ## dan subbagian dengan ###.
- Gunakan paragraf, daftar, kutipan, tabel, tautan https, serta blok kode dengan nama bahasanya.
- Diagram memakai blok kode mermaid berjenis flowchart atau erDiagram yang sederhana, tanpa style, class, subgraph, atau click.
- HTML dan gambar dari alamat luar tidak ditampilkan. Pemilik menambahkan gambar dan sampul di panel.
- Teks (gambar-tersimpan:N) mewakili gambar yang sudah ada. Pertahankan teks itu apa adanya saat merevisi.

Setelah menyimpan, sampaikan judul draf dan bagian yang masih perlu diperiksa pemilik.`

type tokenKey struct{}

// newMCP serves the tools for AI assistants. Every request needs an API token.
func newMCP(db *sql.DB) http.Handler {
	schemas := mcp.NewSchemaCache()
	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return assistant{db, r.Context().Value(tokenKey{}).(int64)}.server(schemas)
	}, &mcp.StreamableHTTPOptions{
		Stateless: true, JSONResponse: true, MaxRequestBodyBytes: 1 << 20,
		// The token, which no browser sends by itself, already stops DNS rebinding.
		// The check would refuse a reverse proxy on the same machine.
		DisableLocalhostProtection: true,
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		scheme, secret, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		id, err := int64(0), sql.ErrNoRows
		if strings.EqualFold(scheme, "Bearer") {
			id, err = useToken(r.Context(), db, strings.TrimSpace(secret))
		}
		if errors.Is(err, sql.ErrNoRows) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			fail(w, 401, "Token tidak ada, salah, atau sudah dicabut.")
			return
		}
		if err != nil {
			storeError(w, err)
			return
		}
		handler.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), tokenKey{}, id)))
	})
}

// assistant holds what one API token may do.
type assistant struct {
	db    *sql.DB
	token int64
}

type listedArticle struct {
	ID          int64    `json:"id"`
	Title       string   `json:"title"`
	Slug        string   `json:"slug"`
	Summary     string   `json:"summary"`
	Tags        []string `json:"tags"`
	Status      string   `json:"status" jsonschema:"draft atau publish"`
	PublishedAt string   `json:"published_at,omitempty"`
	UpdatedAt   string   `json:"updated_at"`
	Editable    bool     `json:"editable" jsonschema:"true jika update_draft dapat mengubah artikel ini"`
}

type articleList struct {
	Articles []listedArticle `json:"articles"`
}

type fullArticle struct {
	listedArticle
	Body string `json:"body_md"`
}

type readInput struct {
	ID int64 `json:"id" jsonschema:"ID dari list_articles"`
}

type draftInput struct {
	Title   string    `json:"title" jsonschema:"Judul, 1-200 karakter"`
	Body    string    `json:"body_md" jsonschema:"Isi artikel dalam Markdown, tanpa mengulang judul"`
	Summary string    `json:"summary" jsonschema:"Ringkasan satu atau dua kalimat, maksimal 300 karakter"`
	Tags    *[]string `json:"tags,omitempty" jsonschema:"Maksimal 10 tag. Pakai tag yang sudah ada jika cocok"`
	Slug    *string   `json:"slug,omitempty" jsonschema:"Alamat artikel. Dibuat dari judul jika tidak diisi"`
}

type revisionInput struct {
	ID        int64     `json:"id" jsonschema:"ID draf"`
	UpdatedAt string    `json:"updated_at" jsonschema:"Nilai updated_at dari pembacaan terakhir. Mencegah suntingan pemilik tertimpa"`
	Title     *string   `json:"title,omitempty" jsonschema:"Judul baru, 1-200 karakter"`
	Body      *string   `json:"body_md,omitempty" jsonschema:"Seluruh isi baru dalam Markdown, bukan hanya bagian yang berubah"`
	Summary   *string   `json:"summary,omitempty" jsonschema:"Ringkasan baru, maksimal 300 karakter"`
	Tags      *[]string `json:"tags,omitempty" jsonschema:"Seluruh tag baru, maksimal 10"`
	Slug      *string   `json:"slug,omitempty" jsonschema:"Alamat baru"`
}

func (a assistant) server(schemas *mcp.SchemaCache) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "lembar", Title: "Lembar CMS", Version: "1.0.0"},
		&mcp.ServerOptions{Instructions: writingGuide, SchemaCache: schemas})
	yes, no := true, false
	mcp.AddTool(server, &mcp.Tool{Name: "list_articles", Title: "Lihat daftar artikel",
		Description: "Mengembalikan semua artikel dan draf tanpa isinya, dari yang terbaru.",
		Annotations: &mcp.ToolAnnotations{Title: "Lihat daftar artikel", ReadOnlyHint: true, OpenWorldHint: &no}}, a.list)
	mcp.AddTool(server, &mcp.Tool{Name: "read_article", Title: "Baca artikel",
		Description: "Mengembalikan satu artikel atau draf beserta isi Markdown-nya.",
		Annotations: &mcp.ToolAnnotations{Title: "Baca artikel", ReadOnlyHint: true, OpenWorldHint: &no}}, a.read)
	mcp.AddTool(server, &mcp.Tool{Name: "create_draft", Title: "Buat draf",
		Description: "Menyimpan artikel baru sebagai draf. Draf tidak terlihat di situs sampai pemilik menerbitkannya di panel.",
		Annotations: &mcp.ToolAnnotations{Title: "Buat draf", DestructiveHint: &no, OpenWorldHint: &no}}, a.create)
	mcp.AddTool(server, &mcp.Tool{Name: "update_draft", Title: "Ubah draf",
		Description: "Mengubah draf yang dibuat dengan koneksi ini. Bagian yang tidak diisi tetap sama. Artikel terbit dan tulisan pemilik tidak dapat diubah.",
		Annotations: &mcp.ToolAnnotations{Title: "Ubah draf", DestructiveHint: &yes, OpenWorldHint: &no}}, a.update)
	return server
}

func (a assistant) listed(item article) listedArticle {
	return listedArticle{ID: item.ID, Title: item.Title, Slug: item.Slug, Summary: item.Summary, Tags: item.Tags, Status: item.Status,
		PublishedAt: item.PublishedAt, UpdatedAt: item.UpdatedAt, Editable: item.tokenID == a.token && item.Status == "draft"}
}

func (a assistant) list(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, articleList, error) {
	items, err := listArticles(ctx, a.db, false)
	list := articleList{Articles: []listedArticle{}}
	for _, item := range items {
		list.Articles = append(list.Articles, a.listed(item))
	}
	return nil, list, toolError(err)
}

func (a assistant) read(ctx context.Context, _ *mcp.CallToolRequest, input readInput) (*mcp.CallToolResult, fullArticle, error) {
	item, err := readArticle(ctx, a.db, input.ID, false)
	if err != nil {
		return nil, fullArticle{}, toolError(err)
	}
	return nil, fullArticle{a.listed(item), hideImages(item.Body)}, nil
}

func (a assistant) create(ctx context.Context, _ *mcp.CallToolRequest, input draftInput) (*mcp.CallToolResult, listedArticle, error) {
	changes, err := draftChanges(articleInput{Title: input.Title, Body: input.Body, Summary: &input.Summary, Tags: input.Tags, Slug: input.Slug}, "")
	if err != nil {
		return nil, listedArticle{}, err
	}
	changes.tokenID = &a.token
	item, err := saveArticle(ctx, a.db, 0, changes)
	if err != nil {
		return nil, listedArticle{}, toolError(err)
	}
	return nil, a.listed(item), nil
}

func (a assistant) update(ctx context.Context, _ *mcp.CallToolRequest, input revisionInput) (*mcp.CallToolResult, listedArticle, error) {
	item, err := a.revise(ctx, input)
	if err != nil {
		return nil, listedArticle{}, toolError(err)
	}
	return nil, a.listed(item), nil
}

// revise checks the draft and saves it in one transaction, so the owner cannot
// publish or edit it in between.
func (a assistant) revise(ctx context.Context, input revisionInput) (article, error) {
	tx, err := beginWrite(ctx, a.db)
	if err != nil {
		return article{}, err
	}
	defer tx.Rollback()
	stored, err := readArticle(ctx, tx, input.ID, false)
	switch {
	case err != nil:
		return article{}, err
	case stored.tokenID != a.token:
		return article{}, refusal("Artikel ini tidak dibuat dengan koneksi ini, jadi hanya pemilik yang dapat mengubahnya. Sampaikan usulan perubahan kepada pemilik.")
	case stored.Status != "draft":
		return article{}, refusal("Artikel ini sudah terbit, jadi hanya pemilik yang dapat mengubahnya. Sampaikan usulan perubahan kepada pemilik.")
	case stored.UpdatedAt != input.UpdatedAt:
		return article{}, refusal("Draf ini berubah sejak terakhir dibaca. Baca lagi dengan read_article, lalu terapkan revisi pada versi terbaru.")
	}
	revision := articleInput{Title: stored.Title, Body: hideImages(stored.Body), Summary: input.Summary, Tags: input.Tags, Slug: input.Slug}
	if input.Title != nil {
		revision.Title = *input.Title
	}
	if input.Body != nil {
		revision.Body = *input.Body
	}
	changes, err := draftChanges(revision, stored.Body)
	if err != nil {
		return article{}, err
	}
	item, err := writeArticle(ctx, tx, stored.ID, changes)
	if err != nil {
		return article{}, err
	}
	return item, tx.Commit()
}

// draftChanges validates like the panel does and never sets a status.
func draftChanges(input articleInput, stored string) (articleChanges, error) {
	body, err := restoreImages(input.Body, stored)
	if err != nil {
		return articleChanges{}, err
	}
	input.Body = body
	changes, fields := input.validate()
	if len(fields) > 0 {
		var problems []string
		for _, name := range slices.Sorted(maps.Keys(fields)) {
			problems = append(problems, name+": "+fields[name])
		}
		return articleChanges{}, refusal(strings.Join(problems, " "))
	}
	return changes, nil
}

// refusal is a message the assistant should read. Other errors stay in the log.
type refusal string

func (r refusal) Error() string { return string(r) }

func toolError(err error) error {
	var known refusal
	switch {
	case err == nil || errors.As(err, &known):
		return err
	case errors.Is(err, sql.ErrNoRows):
		return refusal("Artikel tidak ditemukan.")
	case errors.Is(err, errSlugTaken):
		return refusal("slug: Slug ini sudah dipakai artikel lain.")
	}
	log.Printf("PostgreSQL: %v", err)
	return refusal("Basis data tidak dapat memproses permintaan. Coba lagi nanti.")
}

var storedImage = regexp.MustCompile(`\(gambar-tersimpan:(\d+)\)`)

// hideImages keeps megabytes of image data out of the conversation.
func hideImages(body string) string {
	n := 0
	return embeddedData.ReplaceAllStringFunc(body, func(string) string {
		n++
		return fmt.Sprintf("(gambar-tersimpan:%d)", n)
	})
}

func restoreImages(body, stored string) (string, error) {
	images := embeddedData.FindAllString(stored, -1)
	var err error
	body = storedImage.ReplaceAllStringFunc(body, func(mark string) string {
		n, _ := strconv.Atoi(storedImage.FindStringSubmatch(mark)[1])
		if n < 1 || n > len(images) {
			err = refusal("body_md: " + mark + " tidak ada di artikel ini.")
			return mark
		}
		return images[n-1]
	})
	return body, err
}
