# 01: Competitions, teams, and matches served from Postgres

**What to build:** The schema, generated queries, contract, and read endpoints the Match Center needs, populated by a seed so a fresh clone sees fixtures before any provider sync runs.

Three tables exist: `competitions`, `teams`, and `matches`, each keyed by the provider's numeric ID under a unique constraint. A match references one competition and a home and away team, and stores its kick-off time in UTC, a status (`scheduled`, `live`, `finished`, `postponed`, `cancelled`), and nullable home and away scores. Competitions carry the provider code, name, and emblem URL; teams carry name, short name, crest URL, and club colours.

The OpenAPI contract gains `GET /api/v1/competitions`, `GET /api/v1/matches` with `competition`, `from`, `to`, `status`, `limit`, and `offset`, and `GET /api/v1/matches/{id}`. The list is ordered by kick-off with a stable tiebreak so paging never repeats or skips a fixture, default page size 20, hard cap 100. Handler tests drive the router with a fake match store and assert status, payload shape, filters, paging bounds, and the not-found case; they assert external behaviour only.

**Blocked by:** none.

**Status:** ready-for-agent

- [ ] A migration creates `competitions`, `teams`, and `matches` with provider-ID uniqueness, the competition and team foreign keys, a UTC kick-off column, a constrained status, and nullable scores, plus indexes for the list query's filter and ordering.
- [ ] Seeded competitions, teams, and a few fixtures let a fresh clone see a populated Match Center after migrating, with no sync run and no API token.
- [ ] sqlc queries exist for listing competitions, listing matches ordered by kick-off with a stable tiebreak honouring competition, date-window and status filters, and reading one match with its competition and both teams.
- [ ] Applying the migration to a clean database and regenerating queries both reproduce without manual edits, and the generated code is committed.
- [ ] `GET /api/v1/competitions` returns the stored competitions.
- [ ] `GET /api/v1/matches` honours every filter, defaults `limit` to 20, caps it at 100, rejects offsets above the shared maximum, and tells the caller whether further pages exist.
- [ ] `GET /api/v1/matches/{id}` returns the match with its competition and team context, and 404s for an unknown ID.
- [ ] The Go and TypeScript types are regenerated from the contract and committed, with no hand-written duplicate of a match type.
- [ ] Go tests, `go vet`, formatting, lint, typecheck, and build pass.

## Comments
