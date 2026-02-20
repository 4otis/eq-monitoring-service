-- +goose Up
-- +goose StatementBegin--
CREATE TABLE processed_files (
    id SERIAL PRIMARY KEY,
    filename TEXT NOT NULL,
    file_hash TEXT NOT NULL,
    status TEXT NOT NULL,
    error_message TEXT DEFAULT 'no error',
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(filename, file_hash)
);

CREATE INDEX idx_processed_files_filename ON processed_files(filename);
CREATE INDEX idx_processed_files_status ON processed_files(status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin--
DROP TABLE processed_files;
-- +goose StatementEnd
