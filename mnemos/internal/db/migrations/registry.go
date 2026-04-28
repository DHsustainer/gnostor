package migrations

import (
	"database/sql"
	"fmt"
)

// Migration represents a database migration
type Migration struct {
	Version     int
	Description string
	Up          string
	Down        string
}

// Registry holds all migrations
var Registry = []Migration{
	{
		Version:     1,
		Description: "Initial schema",
		Up: `CREATE TABLE IF NOT EXISTS schema_version (
			version INTEGER PRIMARY KEY,
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			description TEXT
		);`,
		Down: `DROP TABLE IF EXISTS schema_version;`,
	},
}

// RunMigrations executes all pending migrations
func RunMigrations(db *sql.DB) error {
	for _, migration := range Registry {
		if err := runMigration(db, migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", migration.Version, err)
		}
	}
	return nil
}

func runMigration(db *sql.DB, migration Migration) error {
	// Check if migration already applied
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM schema_version WHERE version = ?", migration.Version).Scan(&count)
	if err != nil {
		// Table might not exist yet, run migration
		if err == sql.ErrConnDone {
			count = 0
		} else {
			return err
		}
	}

	if count > 0 {
		return nil // Already applied
	}

	// Run migration
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(migration.Up); err != nil {
		return err
	}

	_, err = tx.Exec(
		"INSERT INTO schema_version (version, description) VALUES (?, ?)",
		migration.Version,
		migration.Description,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}
