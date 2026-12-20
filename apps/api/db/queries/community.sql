-- name: UpsertUserByGoogleSubject :one
INSERT INTO users (google_subject, email, display_name, avatar_url)
VALUES (sqlc.arg('google_subject'), sqlc.arg('email'), sqlc.arg('display_name'), sqlc.narg('avatar_url'))
ON CONFLICT (google_subject) DO UPDATE SET
    email = EXCLUDED.email,
    avatar_url = EXCLUDED.avatar_url,
    updated_at = NOW()
RETURNING id;

-- name: SetDisplayName :exec
UPDATE users
SET display_name = sqlc.arg('display_name'), updated_at = NOW()
WHERE id = sqlc.arg('id');

-- name: SetAvatarSeed :exec
UPDATE users
SET avatar_seed = sqlc.narg('avatar_seed'), updated_at = NOW()
WHERE id = sqlc.arg('id');

-- name: GetUserByID :one
SELECT
    u.id,
    u.email,
    u.display_name,
    u.avatar_url,
    u.avatar_seed,
    u.favorite_team_id,
    ft.name AS favorite_team_name,
    ft.short_name AS favorite_team_short_name,
    ft.crest_url AS favorite_team_crest_url,
    ft.club_colours AS favorite_team_colours
FROM users u
LEFT JOIN teams ft ON ft.id = u.favorite_team_id
WHERE u.id = sqlc.arg('id');

-- name: SetFavoriteTeam :exec
UPDATE users
SET favorite_team_id = sqlc.narg('favorite_team_id'), updated_at = NOW()
WHERE id = sqlc.arg('id');

-- name: ListTeams :many
SELECT id, name, short_name, crest_url, club_colours
FROM teams
ORDER BY name, id;

-- name: ListTopLevelComments :many
SELECT
    c.id,
    c.body,
    c.parent_id,
    c.edited_at,
    c.created_at,
    c.author_id,
    u.display_name AS author_name,
    u.avatar_url AS author_avatar_url,
    u.avatar_seed AS author_avatar_seed,
    ft.id AS favorite_team_id,
    ft.name AS favorite_team_name,
    ft.short_name AS favorite_team_short_name,
    ft.crest_url AS favorite_team_crest_url,
    ft.club_colours AS favorite_team_colours
FROM comments c
JOIN users u ON u.id = c.author_id
LEFT JOIN teams ft ON ft.id = u.favorite_team_id
WHERE c.parent_id IS NULL
  AND (
        (sqlc.narg('article_id')::bigint IS NOT NULL AND c.article_id = sqlc.narg('article_id')::bigint)
        OR (sqlc.narg('match_id')::bigint IS NOT NULL AND c.match_id = sqlc.narg('match_id')::bigint)
      )
ORDER BY c.created_at ASC, c.id ASC
LIMIT sqlc.arg('page_limit') OFFSET sqlc.arg('page_offset');

-- name: ListReplies :many
SELECT
    c.id,
    c.body,
    c.parent_id,
    c.edited_at,
    c.created_at,
    c.author_id,
    u.display_name AS author_name,
    u.avatar_url AS author_avatar_url,
    u.avatar_seed AS author_avatar_seed,
    ft.id AS favorite_team_id,
    ft.name AS favorite_team_name,
    ft.short_name AS favorite_team_short_name,
    ft.crest_url AS favorite_team_crest_url,
    ft.club_colours AS favorite_team_colours
FROM comments c
JOIN users u ON u.id = c.author_id
LEFT JOIN teams ft ON ft.id = u.favorite_team_id
WHERE c.parent_id = ANY(sqlc.arg('parent_ids')::bigint[])
ORDER BY c.parent_id ASC, c.created_at ASC, c.id ASC;

-- name: GetCommentByID :one
SELECT
    c.id,
    c.body,
    c.parent_id,
    c.edited_at,
    c.created_at,
    c.author_id,
    c.article_id,
    c.match_id,
    u.display_name AS author_name,
    u.avatar_url AS author_avatar_url,
    u.avatar_seed AS author_avatar_seed,
    ft.id AS favorite_team_id,
    ft.name AS favorite_team_name,
    ft.short_name AS favorite_team_short_name,
    ft.crest_url AS favorite_team_crest_url,
    ft.club_colours AS favorite_team_colours
FROM comments c
JOIN users u ON u.id = c.author_id
LEFT JOIN teams ft ON ft.id = u.favorite_team_id
WHERE c.id = sqlc.arg('id');

-- name: CreateComment :one
INSERT INTO comments (author_id, article_id, match_id, parent_id, body)
VALUES (
    sqlc.arg('author_id'),
    sqlc.narg('article_id'),
    sqlc.narg('match_id'),
    sqlc.narg('parent_id'),
    sqlc.arg('body')
)
RETURNING id;

-- name: UpdateCommentBody :exec
UPDATE comments
SET body = sqlc.arg('body'), edited_at = NOW(), updated_at = NOW()
WHERE id = sqlc.arg('id');

-- name: DeleteComment :exec
DELETE FROM comments WHERE id = sqlc.arg('id');

-- name: CountReactions :one
SELECT COUNT(*) FROM reactions
WHERE kind = 'upvote'
  AND (
        (sqlc.narg('article_id')::bigint IS NOT NULL AND article_id = sqlc.narg('article_id')::bigint)
        OR (sqlc.narg('match_id')::bigint IS NOT NULL AND match_id = sqlc.narg('match_id')::bigint)
      );

-- name: ViewerUpvoted :one
SELECT EXISTS (
    SELECT 1 FROM reactions
    WHERE kind = 'upvote'
      AND user_id = sqlc.arg('user_id')
      AND (
            (sqlc.narg('article_id')::bigint IS NOT NULL AND article_id = sqlc.narg('article_id')::bigint)
            OR (sqlc.narg('match_id')::bigint IS NOT NULL AND match_id = sqlc.narg('match_id')::bigint)
          )
);

-- name: UpsertArticleReaction :exec
INSERT INTO reactions (user_id, kind, article_id)
VALUES (sqlc.arg('user_id'), 'upvote', sqlc.arg('article_id'))
ON CONFLICT (user_id, kind, article_id) WHERE article_id IS NOT NULL DO NOTHING;

-- name: UpsertMatchReaction :exec
INSERT INTO reactions (user_id, kind, match_id)
VALUES (sqlc.arg('user_id'), 'upvote', sqlc.arg('match_id'))
ON CONFLICT (user_id, kind, match_id) WHERE match_id IS NOT NULL DO NOTHING;

-- name: DeleteArticleReaction :exec
DELETE FROM reactions
WHERE user_id = sqlc.arg('user_id') AND kind = 'upvote' AND article_id = sqlc.arg('article_id');

-- name: DeleteMatchReaction :exec
DELETE FROM reactions
WHERE user_id = sqlc.arg('user_id') AND kind = 'upvote' AND match_id = sqlc.arg('match_id');
