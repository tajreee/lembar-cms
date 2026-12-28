package main

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const maxSlug = 100

var errSlugTaken = errors.New("slug sudah dipakai")

var (
	slugPattern  = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	slugBreak    = regexp.MustCompile(`[^a-z0-9]+`)
	onlyDigits   = regexp.MustCompile(`^[0-9]+$`)
	embeddedData = regexp.MustCompile(`\(data:[^)]*\)`)
)

// slugify never returns only digits: the public route reads digits as an ID.
func slugify(title string) string {
	slug := strings.Trim(slugBreak.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(slug) > maxSlug {
		slug = slug[:maxSlug]
		if cut := strings.LastIndexByte(slug, '-'); cut > 0 {
			slug = slug[:cut]
		}
	}
	switch {
	case slug == "":
		return "artikel"
	case onlyDigits.MatchString(slug):
		return "artikel-" + slug
	}
	return slug
}

func validSlug(slug string) bool {
	return len(slug) <= maxSlug && slugPattern.MatchString(slug) && !onlyDigits.MatchString(slug)
}

func slugTaken(ctx context.Context, tx *sql.Tx, slug string, id int64) (bool, error) {
	var taken bool
	err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM article WHERE slug=$1 AND id<>$2)", slug, id).Scan(&taken)
	return taken, err
}

func freeSlug(ctx context.Context, tx *sql.Tx, base string, id int64) (string, error) {
	slug := base
	for n := 2; ; n++ {
		taken, err := slugTaken(ctx, tx, slug, id)
		if err != nil || !taken {
			return slug, err
		}
		slug = base + "-" + strconv.Itoa(n)
	}
}

// Images are stored inside the Markdown, so they must not count as words.
func readingMinutes(body string) int {
	words := len(strings.Fields(embeddedData.ReplaceAllString(body, "")))
	return max(1, (words+199)/200)
}

func cleanTags(input []string) ([]string, bool) {
	tags, seen := []string{}, map[string]bool{}
	for _, tag := range input {
		tag = strings.Join(strings.Fields(tag), " ")
		key := strings.ToLower(tag)
		if tag == "" || seen[key] {
			continue
		}
		if utf8.RuneCountInString(tag) > 40 || strings.ContainsAny(tag, ",\x00") {
			return nil, false
		}
		seen[key] = true
		tags = append(tags, tag)
	}
	return tags, len(tags) <= 10
}

func validDate(value string) bool {
	date, err := time.Parse(time.DateOnly, value)
	return err == nil && date.Year() > 0 // PostgreSQL has no year zero
}
