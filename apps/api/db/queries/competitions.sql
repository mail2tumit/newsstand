-- name: ListCompetitions :many
SELECT id, provider_id, code, name, emblem_url
FROM competitions
ORDER BY name, id;

-- name: GetCompetitionIDByProviderID :one
SELECT id FROM competitions WHERE provider_id = sqlc.arg(provider_id);

-- name: UpsertCompetition :one
INSERT INTO competitions (
    provider_id,
    code,
    name,
    emblem_url
) VALUES (
    sqlc.arg(provider_id),
    sqlc.arg(code),
    sqlc.arg(name),
    sqlc.arg(emblem_url)
)
ON CONFLICT (provider_id) DO UPDATE SET
    code = EXCLUDED.code,
    name = EXCLUDED.name,
    emblem_url = EXCLUDED.emblem_url,
    updated_at = NOW()
RETURNING id, provider_id, code, name, emblem_url, created_at, updated_at;
