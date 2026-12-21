-- name: ListPosts :many
SELECT
    p.id,
    p.slug,
    p.title,
    p.body,
    p.reference_url,
    p.image_url,
    p.created_at,
    p.author_id,
    u.display_name AS author_name,
    u.avatar_url AS author_avatar_url,
    u.avatar_seed AS author_avatar_seed,
    ft.id AS favorite_team_id,
    ft.name AS favorite_team_name,
    ft.short_name AS favorite_team_short_name,
    ft.crest_url AS favorite_team_crest_url,
    ft.club_colours AS favorite_team_colours
FROM posts p
JOIN users u ON u.id = p.author_id
LEFT JOIN teams ft ON ft.id = u.favorite_team_id
ORDER BY p.created_at DESC, p.id DESC
LIMIT sqlc.arg('page_limit') OFFSET sqlc.arg('page_offset');

-- name: GetPostBySlug :one
SELECT
    p.id,
    p.slug,
    p.title,
    p.body,
    p.reference_url,
    p.image_url,
    p.created_at,
    p.author_id,
    u.display_name AS author_name,
    u.avatar_url AS author_avatar_url,
    u.avatar_seed AS author_avatar_seed,
    ft.id AS favorite_team_id,
    ft.name AS favorite_team_name,
    ft.short_name AS favorite_team_short_name,
    ft.crest_url AS favorite_team_crest_url,
    ft.club_colours AS favorite_team_colours
FROM posts p
JOIN users u ON u.id = p.author_id
LEFT JOIN teams ft ON ft.id = u.favorite_team_id
WHERE p.slug = sqlc.arg('slug');

-- name: GetPostByID :one
SELECT
    p.id,
    p.slug,
    p.title,
    p.body,
    p.reference_url,
    p.image_url,
    p.created_at,
    p.author_id,
    u.display_name AS author_name,
    u.avatar_url AS author_avatar_url,
    u.avatar_seed AS author_avatar_seed,
    ft.id AS favorite_team_id,
    ft.name AS favorite_team_name,
    ft.short_name AS favorite_team_short_name,
    ft.crest_url AS favorite_team_crest_url,
    ft.club_colours AS favorite_team_colours
FROM posts p
JOIN users u ON u.id = p.author_id
LEFT JOIN teams ft ON ft.id = u.favorite_team_id
WHERE p.id = sqlc.arg('id');

-- name: CreatePost :one
INSERT INTO posts (author_id, slug, title, body, reference_url, image_url)
VALUES (
    sqlc.arg('author_id'),
    sqlc.arg('slug'),
    sqlc.arg('title'),
    sqlc.arg('body'),
    sqlc.narg('reference_url'),
    sqlc.narg('image_url')
)
RETURNING id;

-- name: DeletePost :exec
DELETE FROM posts WHERE id = sqlc.arg('id');
