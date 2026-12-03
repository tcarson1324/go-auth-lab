package database

import (
	"database/sql"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const DefaultURL = "host=/var/run/postgresql dbname=go_auth_lab user=taylor"
const DefaultTestURL = "host=/var/run/postgresql dbname=go_auth_lab_test user=taylor"

// Open uses the named environment variable, falling back to the local database.
func Open(envKey, fallback string) (*sql.DB, error) {
	dsn := os.Getenv(envKey)
	if dsn == "" {
		dsn = fallback
	}
	return sql.Open("pgx", dsn)
}
