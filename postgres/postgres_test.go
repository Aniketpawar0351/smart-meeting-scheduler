package postgres_test

import (
	"os"
	"testing"

	"log/slog"

	"github.com/Aniketpawar0351/smart-meeting-scheduler/config"
	"github.com/Aniketpawar0351/smart-meeting-scheduler/postgres" // Import the postgres package
	"github.com/jmoiron/sqlx"
)

// Global test store for tests
var testStore *postgres.DBStore // Use the DBStore from the imported package

// Test helper functions
func testOpenInitDB(t *testing.T) *sqlx.DB {
	if testStore != nil && testStore.DB != nil {
		return testStore.DB
	}

	// Load configuration from .env file
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("Error loading config: %v", err)
	}

	// Set up logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	testStore = postgres.NewDB(cfg.DB, logger)

	// Pass the test database name from the config
	if err := testStore.Open(cfg.DB.Test); err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	return testStore.DB
}

func testCloseInitDB(t *testing.T, db *sqlx.DB) {
	if testStore != nil {
		if err := testStore.Close(); err != nil { // Use testStore.Close (from postgres package)
			t.Fatalf("Failed to close test database: %v", err)
		}
		testStore = nil
	}
}
