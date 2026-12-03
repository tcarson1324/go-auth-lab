# go-auth-lab

## Database migrations

Schema changes are managed with [Goose](https://github.com/pressly/goose).
Run these commands from the repository root. PostgreSQL and the target database
must already exist; migrations create tables, not databases.

The application and migration command read `DATABASE_URL`. Tests read
`TEST_DATABASE_URL`. When unset, they use the existing local connections:

- Application: `host=/var/run/postgresql dbname=go_auth_lab user=taylor`
- Tests: `host=/var/run/postgresql dbname=go_auth_lab_test user=taylor`

```sh
# Apply pending migrations before starting the application.
go run ./cmd/migrate up
go run ./cmd/migrate status
go run .

# Migrate the test database, then run tests.
export TEST_DATABASE_URL='host=/var/run/postgresql dbname=go_auth_lab_test user=taylor'
DATABASE_URL="$TEST_DATABASE_URL" go run ./cmd/migrate up
go test ./...

# Create the next SQL migration; fill in its Up and Down sections.
go run ./cmd/migrate create add_note_title sql

# Roll back the latest migration on the selected database.
go run ./cmd/migrate down
```

Migrations run explicitly, not automatically on application startup or in tests.
Goose records applied versions in `goose_db_version`. Add a new migration for
subsequent schema changes instead of editing an applied file.

### Existing databases

`00001_initial_schema.sql` matches the inspected local application schema. It
uses `CREATE TABLE IF NOT EXISTS` to adopt the existing tables without replacing
their data. It also makes `sessions.csrf_token` non-null to align the legacy test
database with the application database. If existing sessions have null tokens,
resolve those sessions before applying the migration; it will fail atomically.

`IF NOT EXISTS` does not validate other schema differences. For a different
existing database, compare its schema with the migration before applying it.
Rolling back the initial migration drops all three tables and their data,
including tables adopted from the original database.
