package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
	_ "time/tzdata" // TZ works in images without zone files
)

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func run(args []string) error {
	if len(args) > 1 || (len(args) == 1 && args[0] != "init-owner" && args[0] != "backup") {
		return errors.New("gunakan cms [init-owner|backup]")
	}
	dbPath := envOr("CMS_DB_PATH", "data/cms.sqlite")
	db, err := openStore(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	if len(args) == 1 && args[0] == "backup" {
		file, err := backup(db, dbPath, time.Now())
		if err == nil {
			log.Printf("Cadangan tersimpan: %s", file)
		}
		return err
	}
	if len(args) == 1 {
		if err := createOwner(db, os.Getenv("CMS_OWNER_PASSWORD")); err != nil {
			return fmt.Errorf("gagal menyiapkan pemilik: %w", err)
		}
		log.Print("Pemilik pertama siap.")
		return nil
	}
	var exists bool
	if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM owner WHERE id=1)").Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return errors.New("jalankan init-owner pada basis data ini terlebih dahulu")
	}
	secure, err := strconv.ParseBool(envOr("CMS_COOKIE_SECURE", "false"))
	if err != nil {
		return fmt.Errorf("CMS_COOKIE_SECURE: %w", err)
	}
	server := &http.Server{
		Addr:              envOr("CMS_ADDR", "127.0.0.1:8080"),
		Handler:           withPanel(newHandler(db, secure), db, os.Getenv("CMS_PANEL_DIR")),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	log.Printf("Mendengarkan pada %s", server.Addr)
	select {
	case err := <-failed:
		return err
	case <-stop.Done():
		log.Print("Menyelesaikan permintaan yang berjalan.")
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		return server.Shutdown(ctx)
	}
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
