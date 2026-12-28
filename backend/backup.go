package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const keptBackups = 10

// backup writes a consistent copy next to the database, also while the service runs.
func backup(db *sql.DB, dbPath string, now time.Time) (string, error) {
	dir := filepath.Join(filepath.Dir(dbPath), "backups")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	target := filepath.Join(dir, "cms-"+now.UTC().Format("20060102T150405.000Z")+".sqlite")
	if _, err := db.Exec("VACUUM INTO ?", target); err != nil {
		return "", fmt.Errorf("cadangan: %w", err)
	}
	old, err := filepath.Glob(filepath.Join(dir, "cms-*.sqlite"))
	if err != nil {
		return target, err
	}
	slices.Sort(old)
	for len(old) > keptBackups {
		if err := os.Remove(old[0]); err != nil {
			return target, err
		}
		old = old[1:]
	}
	return target, nil
}
