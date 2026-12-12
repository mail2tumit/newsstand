-- name: UpsertTeam :one
INSERT INTO teams (
    provider_id,
    name,
    short_name,
    crest_url,
    club_colours
) VALUES (
    sqlc.arg(provider_id),
    sqlc.arg(name),
    sqlc.arg(short_name),
    sqlc.arg(crest_url),
    sqlc.arg(club_colours)
)
ON CONFLICT (provider_id) DO UPDATE SET
    name = EXCLUDED.name,
    short_name = EXCLUDED.short_name,
    crest_url = EXCLUDED.crest_url,
    club_colours = EXCLUDED.club_colours,
    updated_at = NOW()
RETURNING id, provider_id, name, short_name, crest_url, club_colours, created_at, updated_at;

-- name: GetTeamIDByProviderID :one
SELECT id FROM teams WHERE provider_id = sqlc.arg(provider_id);
