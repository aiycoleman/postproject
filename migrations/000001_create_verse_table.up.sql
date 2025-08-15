-- Filename: migrations/000001_create_verse_table.up.sql
CREATE TABLE IF NOT EXISTS verse (
    id bigserial PRIMARY KEY,
    owner int NOT NULL,
    verse text NOT NULL,
    description text NOT NULL,
    created_at timestamp(0) WITH TIME ZONE NOT NULL DEFAULT NOW(),
    FOREIGN KEY (owner) REFERENCES users(id) ON DELETE CASCADE
);
