package db

import (
	"database/sql"
	"os"
)

func RunMigrations(db *sql.DB) error {
	sqlBytes, err := os.ReadFile("internal/db/migration.sql")
	if err != nil {
		return err
	}

	_, err = db.Exec(string(sqlBytes))
	if err != nil {
		return err
	}

	return nil
}
