package database

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type MigrationStatus struct {
	Version string
	Applied bool
}

func ensureSchemaMigrations(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`)
	return err
}

func getMigrationVersions() ([]string, error) {
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("failed to read embedded migrations: %w", err)
	}

	var versions []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".up.sql") {
			version := strings.TrimSuffix(name, ".up.sql")
			versions = append(versions, version)
		}
	}
	sort.Strings(versions)
	return versions, nil
}

func getAppliedMap(db *sql.DB) (map[string]bool, error) {
	rows, err := db.Query(`SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}
	return applied, rows.Err()
}

func MigrateUp(db *sql.DB) ([]string, error) {
	if err := ensureSchemaMigrations(db); err != nil {
		return nil, err
	}

	versions, err := getMigrationVersions()
	if err != nil {
		return nil, err
	}

	applied, err := getAppliedMap(db)
	if err != nil {
		return nil, err
	}

	var newlyApplied []string
	for _, version := range versions {
		if applied[version] {
			continue
		}

		sqlBytes, err := migrationFiles.ReadFile("migrations/" + version + ".up.sql")
		if err != nil {
			return newlyApplied, fmt.Errorf("read up migration %s: %w", version, err)
		}

		tx, err := db.Begin()
		if err != nil {
			return newlyApplied, err
		}

		if _, err := tx.Exec(string(sqlBytes)); err != nil {
			_ = tx.Rollback()
			return newlyApplied, fmt.Errorf("execute up migration %s: %w", version, err)
		}

		if _, err := tx.Exec(`INSERT INTO schema_migrations (version) VALUES (?)`, version); err != nil {
			_ = tx.Rollback()
			return newlyApplied, fmt.Errorf("record migration %s: %w", version, err)
		}

		if err := tx.Commit(); err != nil {
			return newlyApplied, err
		}

		newlyApplied = append(newlyApplied, version)
	}

	return newlyApplied, nil
}

func MigrateDown(db *sql.DB, steps int) ([]string, error) {
	if err := ensureSchemaMigrations(db); err != nil {
		return nil, err
	}

	if steps <= 0 {
		steps = 1
	}

	rows, err := db.Query(`SELECT version FROM schema_migrations ORDER BY version DESC LIMIT ?`, steps)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var toRollback []string
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		toRollback = append(toRollback, version)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var rolledBack []string
	for _, version := range toRollback {
		sqlBytes, err := migrationFiles.ReadFile("migrations/" + version + ".down.sql")
		if err != nil {
			return rolledBack, fmt.Errorf("read down migration %s: %w", version, err)
		}

		tx, err := db.Begin()
		if err != nil {
			return rolledBack, err
		}

		if _, err := tx.Exec(string(sqlBytes)); err != nil {
			_ = tx.Rollback()
			return rolledBack, fmt.Errorf("execute down migration %s: %w", version, err)
		}

		if _, err := tx.Exec(`DELETE FROM schema_migrations WHERE version = ?`, version); err != nil {
			_ = tx.Rollback()
			return rolledBack, fmt.Errorf("delete migration record %s: %w", version, err)
		}

		if err := tx.Commit(); err != nil {
			return rolledBack, err
		}

		rolledBack = append(rolledBack, version)
	}

	return rolledBack, nil
}

func GetMigrationStatus(db *sql.DB) ([]MigrationStatus, error) {
	if err := ensureSchemaMigrations(db); err != nil {
		return nil, err
	}

	versions, err := getMigrationVersions()
	if err != nil {
		return nil, err
	}

	applied, err := getAppliedMap(db)
	if err != nil {
		return nil, err
	}

	statuses := make([]MigrationStatus, 0, len(versions))
	for _, v := range versions {
		statuses = append(statuses, MigrationStatus{
			Version: v,
			Applied: applied[v],
		})
	}
	return statuses, nil
}
