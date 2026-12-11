-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    google_subject TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL DEFAULT '',
    display_name TEXT NOT NULL DEFAULT '',
    avatar_url TEXT,
    favorite_team_id BIGINT REFERENCES teams (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS comments (
    id BIGSERIAL PRIMARY KEY,
    author_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    article_id BIGINT REFERENCES articles (id) ON DELETE CASCADE,
    match_id BIGINT REFERENCES matches (id) ON DELETE CASCADE,
    parent_id BIGINT REFERENCES comments (id) ON DELETE CASCADE,
    body TEXT NOT NULL CHECK (char_length(body) BETWEEN 1 AND 2000),
    edited_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT comments_exactly_one_target_check CHECK (
        (article_id IS NULL) <> (match_id IS NULL)
    )
);

CREATE INDEX IF NOT EXISTS comments_article_idx ON comments (article_id, parent_id, created_at, id);
CREATE INDEX IF NOT EXISTS comments_match_idx ON comments (match_id, parent_id, created_at, id);
CREATE INDEX IF NOT EXISTS comments_parent_idx ON comments (parent_id);

CREATE TABLE IF NOT EXISTS reactions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind = 'upvote'),
    article_id BIGINT REFERENCES articles (id) ON DELETE CASCADE,
    match_id BIGINT REFERENCES matches (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT reactions_exactly_one_target_check CHECK (
        (article_id IS NULL) <> (match_id IS NULL)
    )
);

CREATE UNIQUE INDEX IF NOT EXISTS reactions_user_article_key
    ON reactions (user_id, kind, article_id) WHERE article_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS reactions_user_match_key
    ON reactions (user_id, kind, match_id) WHERE match_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS reactions_article_idx ON reactions (article_id);
CREATE INDEX IF NOT EXISTS reactions_match_idx ON reactions (match_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS reactions;
DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
