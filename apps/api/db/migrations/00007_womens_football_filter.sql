-- +goose Up
-- +goose StatementBegin
ALTER TABLE articles
    ADD COLUMN IF NOT EXISTS is_womens_football BOOLEAN NOT NULL DEFAULT false;
-- +goose StatementEnd

-- Backfill: classify stored articles with the same signals the Go ingest
-- derivation uses (internal/articles/womens.go IsWomensFootball). The two
-- implementations must stay in sync: SQL LIKE substring matching is
-- deliberately at least as broad as the Go word-boundary keyword check.
-- +goose StatementBegin
UPDATE articles
SET is_womens_football = true
WHERE lower(source_url) LIKE '%women%'
   OR lower(title || ' ' || summary) LIKE '%women%'
   OR lower(title || ' ' || summary) LIKE '%wsl%'
   OR lower(title || ' ' || summary) LIKE '%lionesses%'
   OR lower(title || ' ' || summary) LIKE '%uswnt%'
   OR lower(title || ' ' || summary) LIKE '%frauen%';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE articles
    DROP COLUMN IF EXISTS is_womens_football;
-- +goose StatementEnd
