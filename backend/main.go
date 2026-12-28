package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func run(args []string) error {
	if len(args) > 1 || (len(args) == 1 && args[0] != "init-owner") {
		return errors.New("gunakan cms [init-owner]")
	}
	db, err := openStore(envOr("CMS_DB_PATH", "data/cms.sqlite"))
	if err != nil {
		return err
	}
	defer db.Close()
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
		Handler:           newHandler(db, secure),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Mendengarkan pada %s", server.Addr)
	return server.ListenAndServe()
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
