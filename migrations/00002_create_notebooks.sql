-- +goose Up
CREATE TABLE notebooks (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(id),
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX notebooks_user_id_idx ON notebooks (user_id);

-- +goose Down
DROP TABLE notebooks;
