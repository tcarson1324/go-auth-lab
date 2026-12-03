-- +goose Up
-- IF NOT EXISTS adopts the existing manually created schema without deleting data.
CREATE TABLE IF NOT EXISTS users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sessions (
    token_hash text PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(id),
    expires_at timestamptz NOT NULL,
    csrf_token text NOT NULL
);

CREATE TABLE IF NOT EXISTS notes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(id),
    content text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- The legacy test database allowed NULL CSRF tokens; match the application schema.
-- Fail rather than silently changing existing sessions if NULL values remain.
ALTER TABLE sessions ALTER COLUMN csrf_token SET NOT NULL;

-- +goose Down
DROP TABLE notes;
DROP TABLE sessions;
DROP TABLE users;
