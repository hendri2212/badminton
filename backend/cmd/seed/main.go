package main

import (
	"fmt"
	"log"

	"badminton-tracker/config"
	"badminton-tracker/database"
	"badminton-tracker/database/seeders"
)

func main() {
	cfg := config.Load()
	db, err := database.OpenSQLite(cfg.DBPath)
	if err != nil {
		log.Fatalf("database init error: %v", err)
	}
	defer db.Close()

	if _, err := database.MigrateUp(db); err != nil {
		log.Fatalf("auto-migrate before seed failed: %v", err)
	}

	seeded, err := seeders.Seed(db)
	if err != nil {
		log.Fatalf("seeding failed: %v", err)
	}
	if !seeded {
		fmt.Println("Database sudah memiliki data, seeder dilewati.")
		return
	}
	fmt.Println("Seeder berhasil: 8 anggota, 3 sesi latihan, dan data kehadiran/iuran dibuat.")
}
