-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS competitions (
    id BIGSERIAL PRIMARY KEY,
    provider_id BIGINT NOT NULL UNIQUE,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    emblem_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS teams (
    id BIGSERIAL PRIMARY KEY,
    provider_id BIGINT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    short_name TEXT,
    crest_url TEXT,
    club_colours TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS matches (
    id BIGSERIAL PRIMARY KEY,
    provider_id BIGINT NOT NULL UNIQUE,
    competition_id BIGINT NOT NULL REFERENCES competitions (id) ON DELETE RESTRICT,
    home_team_id BIGINT NOT NULL REFERENCES teams (id) ON DELETE RESTRICT,
    away_team_id BIGINT NOT NULL REFERENCES teams (id) ON DELETE RESTRICT,
    kickoff_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL,
    home_score INT,
    away_score INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT matches_status_check CHECK (
        status IN ('scheduled', 'live', 'finished', 'postponed', 'cancelled')
    ),
    CONSTRAINT matches_distinct_teams_check CHECK (home_team_id <> away_team_id),
    CONSTRAINT matches_score_shape_check CHECK (
        (home_score IS NULL) = (away_score IS NULL)
    )
);

CREATE INDEX IF NOT EXISTS matches_kickoff_at_id_idx ON matches (kickoff_at ASC, id ASC);
CREATE INDEX IF NOT EXISTS matches_competition_id_idx ON matches (competition_id);
CREATE INDEX IF NOT EXISTS matches_status_idx ON matches (status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS matches;
DROP TABLE IF EXISTS teams;
DROP TABLE IF EXISTS competitions;
-- +goose StatementEnd
