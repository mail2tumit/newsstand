-- name: ListMatches :many
SELECT
    m.id,
    m.provider_id,
    m.kickoff_at,
    m.status,
    m.home_score,
    m.away_score,
    c.id AS competition_id,
    c.code AS competition_code,
    c.name AS competition_name,
    c.emblem_url AS competition_emblem_url,
    home.id AS home_team_id,
    home.name AS home_team_name,
    home.short_name AS home_team_short_name,
    home.crest_url AS home_team_crest_url,
    home.club_colours AS home_team_colours,
    away.id AS away_team_id,
    away.name AS away_team_name,
    away.short_name AS away_team_short_name,
    away.crest_url AS away_team_crest_url,
    away.club_colours AS away_team_colours
FROM matches m
JOIN competitions c ON c.id = m.competition_id
JOIN teams home ON home.id = m.home_team_id
JOIN teams away ON away.id = m.away_team_id
WHERE (
        sqlc.narg('competition')::text IS NULL
        OR c.code = sqlc.narg('competition')::text
    )
  AND (
        sqlc.narg('from_kickoff')::timestamptz IS NULL
        OR m.kickoff_at >= sqlc.narg('from_kickoff')::timestamptz
    )
  AND (
        sqlc.narg('to_kickoff')::timestamptz IS NULL
        OR m.kickoff_at < sqlc.narg('to_kickoff')::timestamptz
    )
  AND (
        sqlc.narg('status')::text IS NULL
        OR m.status = sqlc.narg('status')::text
    )
ORDER BY m.kickoff_at ASC, m.id ASC
LIMIT sqlc.arg('page_limit') OFFSET sqlc.arg('page_offset');

-- name: GetMatchByID :one
SELECT
    m.id,
    m.provider_id,
    m.kickoff_at,
    m.status,
    m.home_score,
    m.away_score,
    c.id AS competition_id,
    c.code AS competition_code,
    c.name AS competition_name,
    c.emblem_url AS competition_emblem_url,
    home.id AS home_team_id,
    home.name AS home_team_name,
    home.short_name AS home_team_short_name,
    home.crest_url AS home_team_crest_url,
    home.club_colours AS home_team_colours,
    away.id AS away_team_id,
    away.name AS away_team_name,
    away.short_name AS away_team_short_name,
    away.crest_url AS away_team_crest_url,
    away.club_colours AS away_team_colours
FROM matches m
JOIN competitions c ON c.id = m.competition_id
JOIN teams home ON home.id = m.home_team_id
JOIN teams away ON away.id = m.away_team_id
WHERE m.id = sqlc.arg('id');

-- name: UpsertMatch :one
INSERT INTO matches (
    provider_id,
    competition_id,
    home_team_id,
    away_team_id,
    kickoff_at,
    status,
    home_score,
    away_score
) VALUES (
    sqlc.arg(provider_id),
    sqlc.arg(competition_id),
    sqlc.arg(home_team_id),
    sqlc.arg(away_team_id),
    sqlc.arg(kickoff_at),
    sqlc.arg(status),
    sqlc.arg(home_score),
    sqlc.arg(away_score)
)
ON CONFLICT (provider_id) DO UPDATE SET
    competition_id = EXCLUDED.competition_id,
    home_team_id = EXCLUDED.home_team_id,
    away_team_id = EXCLUDED.away_team_id,
    kickoff_at = EXCLUDED.kickoff_at,
    status = EXCLUDED.status,
    home_score = EXCLUDED.home_score,
    away_score = EXCLUDED.away_score,
    updated_at = NOW()
RETURNING id, provider_id, competition_id, home_team_id, away_team_id, kickoff_at, status, home_score, away_score, created_at, updated_at;
