package main

import (
	"log"
	"net/http"
	"time"

	"badminton-tracker/config"
	"badminton-tracker/database"
	"badminton-tracker/internal/routes"
)

func main() {
	cfg := config.Load()

	db, err := database.OpenSQLite(cfg.DBPath)
	if err != nil {
		log.Fatalf("database init error: %v", err)
	}
	defer db.Close()

	applied, err := database.MigrateUp(db)
	if err != nil {
		log.Fatalf("auto-migration error: %v", err)
	}
	if len(applied) > 0 {
		log.Printf("applied %d migration(s): %v", len(applied), applied)
	}

	handler := routes.Register(db, cfg.CORSOrigin)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("Badminton Tracker API berjalan di http://localhost:%s (SQLite: %s)", cfg.Port, cfg.DBPath)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
