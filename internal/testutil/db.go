package testutil

import (
	"database/sql"
	"testing"

	"go-auth-lab/internal/database"
)

func SetupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := database.Open("TEST_DATABASE_URL", database.DefaultTestURL)
	if err != nil {
		t.Fatalf("could not open test database: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("could not close database: %v", err)
		}
	})

	if err := db.Ping(); err != nil {
		t.Fatalf("could not connect to test database: %v", err)
	}
	return db
}
