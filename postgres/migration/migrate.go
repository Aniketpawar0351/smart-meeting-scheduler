package migration

import (
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/file"

	"github.com/jmoiron/sqlx"
)

func ApplyMigrations(db *sqlx.DB, migrationPath string) error {
	driver, err := postgres.WithInstance(db.DB, &postgres.Config{})
	if err != nil {
		return err
	}

	sourceInstance, err := (&file.File{}).Open("file://" + migrationPath)
	if err != nil {
		return err
	}

	m, err := migrate.NewWithInstance("file", sourceInstance, "postgres", driver)
	if err != nil {
		return err
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}

	return nil
}
