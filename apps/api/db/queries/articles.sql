-- name: ListArticles :many
SELECT
    a.id,
    a.slug,
    a.title,
    a.summary,
    a.source_url,
    a.image_url,
    a.published_at,
    a.league,
    s.id AS source_id,
    s.name AS source_name,
    s.slug AS source_slug
FROM articles a
JOIN sources s ON s.id = a.source_id
WHERE a.is_womens_football = false
  AND (
        cardinality(sqlc.arg(leagues)::text[]) = 0
        OR a.league = ANY (sqlc.arg(leagues)::text[])
    )
  AND (
        cardinality(sqlc.arg(sources)::text[]) = 0
        OR s.slug = ANY (sqlc.arg(sources)::text[])
    )
ORDER BY a.published_at DESC, a.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: GetArticleBySlug :one
SELECT
    a.id,
    a.slug,
    a.title,
    a.summary,
    a.source_url,
    a.image_url,
    a.published_at,
    a.league,
    s.id AS source_id,
    s.name AS source_name,
    s.slug AS source_slug
FROM articles a
JOIN sources s ON s.id = a.source_id
WHERE a.slug = sqlc.arg(slug);

-- name: ListSources :many
SELECT id, slug, name, feed_url
FROM sources
ORDER BY name;

-- name: UpsertArticle :one
INSERT INTO articles (
    source_id,
    guid,
    slug,
    title,
    summary,
    source_url,
    image_url,
    published_at,
    league,
    is_womens_football
) VALUES (
    sqlc.arg(source_id),
    sqlc.arg(guid),
    sqlc.arg(slug),
    sqlc.arg(title),
    sqlc.arg(summary),
    sqlc.arg(source_url),
    sqlc.arg(image_url),
    sqlc.arg(published_at),
    sqlc.arg(league),
    sqlc.arg(is_womens_football)
)
ON CONFLICT (source_id, guid) DO UPDATE SET
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    source_url = EXCLUDED.source_url,
    image_url = EXCLUDED.image_url,
    published_at = EXCLUDED.published_at,
    league = EXCLUDED.league,
    is_womens_football = EXCLUDED.is_womens_football,
    updated_at = NOW()
RETURNING id, slug;
