-- name: ListCompetitions :many
SELECT id, provider_id, code, name, emblem_url
FROM competitions
ORDER BY name, id;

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
