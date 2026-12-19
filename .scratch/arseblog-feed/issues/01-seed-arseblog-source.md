# 01 - Seed Arseblog source

Status: ready-for-agent

## Goal

Add Arseblog to the configured Sources so the existing worker ingests its feed.

## Tasks

- Add migration `00009_seed_arseblog_source.sql`.
- Insert source `arseblog` / `Arseblog` / `https://arseblog.com/feed/` idempotently.
- Add a reversible Down migration that removes the source.
- Add a migration/fixture check that the feed URL and slug match Arseblog's live feed shape.

## Acceptance

- `goose up` applies migration 00009 without error on a fresh database.
- `GET /api/v1/sources` includes `arseblog` after migration.
- The worker can ingest the live feed once network is available.
- `go test ./...` passes.

## Comments

(none yet)
