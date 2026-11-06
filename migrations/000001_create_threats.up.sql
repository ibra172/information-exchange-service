CREATE TABLE IF NOT EXISTS threats (
    md5 TEXT PRIMARY KEY CHECK (md5 ~ '^[a-f0-9]{32}$'),
    name TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 255),
    description TEXT NOT NULL DEFAULT '' CHECK (char_length(description) <= 2000),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
