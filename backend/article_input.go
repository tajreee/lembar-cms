package main

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// RawMessage keeps an omitted status distinct from an explicit JSON null.
// Omitted metadata keeps its stored value.
type articleInput struct {
	Title       string          `json:"title"`
	Body        string          `json:"body_md"`
	Status      json.RawMessage `json:"status"`
	Cover       *string         `json:"cover"`
	Slug        *string         `json:"slug"`
	Summary     *string         `json:"summary"`
	Tags        *[]string       `json:"tags"`
	PublishedAt *string         `json:"published_at"`
}

type articleChanges struct {
	Title       string
	Body        string
	Status      *string
	Cover       *coverImage
	Slug        *string // an empty slug is generated from the title
	Summary     *string
	Tags        *string // JSON array
	PublishedAt *string
	tokenID     *int64 // the API token that creates the article
}

func (input articleInput) validate() (articleChanges, map[string]string) {
	changes := articleChanges{Title: strings.TrimSpace(input.Title), Body: input.Body}
	fields := make(map[string]string)
	if input.Cover != nil {
		var ok bool
		changes.Cover, ok = parseCover(*input.Cover)
		if !ok {
			fields["cover"] = "Sampul harus berupa JPG, PNG, atau WebP hingga 2 MB."
		}
	}
	if n := utf8.RuneCountInString(changes.Title); n < 1 || n > 200 {
		fields["title"] = "Judul harus memuat 1–200 karakter."
	}
	if strings.TrimSpace(changes.Body) == "" {
		fields["body_md"] = "Isi artikel wajib diisi."
	}
	// PostgreSQL text cannot hold a NUL character.
	if strings.ContainsRune(changes.Title, 0) {
		fields["title"] = "Judul memuat karakter yang tidak didukung."
	}
	if strings.ContainsRune(changes.Body, 0) {
		fields["body_md"] = "Isi artikel memuat karakter yang tidak didukung."
	}
	if input.Status != nil {
		var status string
		if err := json.Unmarshal(input.Status, &status); err != nil || (status != "draft" && status != "publish") {
			fields["status"] = "Pilih draft atau publish."
		} else {
			changes.Status = &status
		}
	}
	if input.Slug != nil {
		slug := strings.TrimSpace(*input.Slug)
		if slug != "" && !validSlug(slug) {
			fields["slug"] = "Gunakan huruf kecil, angka, dan tanda hubung, dengan minimal satu huruf."
		}
		changes.Slug = &slug
	}
	if input.Summary != nil {
		summary := strings.Join(strings.Fields(*input.Summary), " ")
		if utf8.RuneCountInString(summary) > 300 {
			fields["summary"] = "Ringkasan maksimal 300 karakter."
		}
		if strings.ContainsRune(summary, 0) {
			fields["summary"] = "Ringkasan memuat karakter yang tidak didukung."
		}
		changes.Summary = &summary
	}
	if input.Tags != nil {
		tags, ok := cleanTags(*input.Tags)
		if !ok {
			fields["tags"] = "Gunakan maksimal 10 tag, masing-masing hingga 40 karakter."
		}
		encoded, _ := json.Marshal(tags)
		text := string(encoded)
		changes.Tags = &text
	}
	if input.PublishedAt != nil {
		if *input.PublishedAt != "" && !validDate(*input.PublishedAt) {
			fields["published_at"] = "Masukkan tanggal yang valid."
		}
		changes.PublishedAt = input.PublishedAt
	}
	return changes, fields
}
