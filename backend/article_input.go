package main

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// RawMessage keeps an omitted status distinct from an explicit JSON null.
type articleInput struct {
	Title  string          `json:"title"`
	Body   string          `json:"body_md"`
	Status json.RawMessage `json:"status"`
	Cover  *string         `json:"cover"`
}

type articleChanges struct {
	Title  string
	Body   string
	Status *string
	Cover  *coverImage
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
	if input.Status != nil {
		var status string
		if err := json.Unmarshal(input.Status, &status); err != nil || (status != "draft" && status != "publish") {
			fields["status"] = "Pilih draft atau publish."
		} else {
			changes.Status = &status
		}
	}
	return changes, fields
}
