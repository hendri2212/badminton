package main

import (
	"flag"
	"fmt"
	"log"

	"badminton-tracker/config"
	"badminton-tracker/database"
)

func main() {
	action := flag.String("action", "up", "Migration action: up | down | status")
	steps := flag.Int("steps", 1, "Number of steps for down migration")
	flag.Parse()

	cfg := config.Load()
	db, err := database.OpenSQLite(cfg.DBPath)
	if err != nil {
		log.Fatalf("database init error: %v", err)
	}
	defer db.Close()

	switch *action {
	case "up":
		applied, err := database.MigrateUp(db)
		if err != nil {
			log.Fatalf("migrate up failed: %v", err)
		}
		if len(applied) == 0 {
			fmt.Println("Semua migration sudah up-to-date.")
			return
		}
		for _, v := range applied {
			fmt.Printf("[UP] %s\n", v)
		}
	case "down":
		rolledBack, err := database.MigrateDown(db, *steps)
		if err != nil {
			log.Fatalf("migrate down failed: %v", err)
		}
		if len(rolledBack) == 0 {
			fmt.Println("Tidak ada migration yang di-rollback.")
			return
		}
		for _, v := range rolledBack {
			fmt.Printf("[DOWN] %s\n", v)
		}
	case "status":
		statuses, err := database.GetMigrationStatus(db)
		if err != nil {
			log.Fatalf("migration status failed: %v", err)
		}
		for _, s := range statuses {
			state := "PENDING"
			if s.Applied {
				state = "APPLIED"
			}
			fmt.Printf("%-10s %s\n", state, s.Version)
		}
	default:
		log.Fatalf("unknown action %q (use up, down, or status)", *action)
	}
}
