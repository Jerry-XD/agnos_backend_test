package app

import (
	"database/sql"

	migrate "github.com/rubenv/sql-migrate"
)

const migrationsDir = "migrations"

// Migrate applies pending "up" migrations (plain SQL — no ORM auto-migration).
func Migrate(db *sql.DB) (int, error) {
	source := &migrate.FileMigrationSource{Dir: migrationsDir}
	return migrate.Exec(db, "postgres", source, migrate.Up)
}

// MigrateDown rolls back max migrations (0 = all).
func MigrateDown(db *sql.DB, max int) (int, error) {
	source := &migrate.FileMigrationSource{Dir: migrationsDir}
	if max > 0 {
		return migrate.ExecMax(db, "postgres", source, migrate.Down, max)
	}
	return migrate.Exec(db, "postgres", source, migrate.Down)
}
