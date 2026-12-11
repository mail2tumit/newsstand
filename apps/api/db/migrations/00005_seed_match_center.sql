-- +goose Up
-- +goose StatementBegin
-- Seed rows carry the provider's real IDs for competitions, teams, and
-- fixtures, so the first sync updates them in place instead of inserting
-- duplicates beside them. Kick-offs are relative to NOW() so the seeded
-- fixtures stay upcoming on any fresh clone; the first sync replaces them
-- with the provider's real dates.
INSERT INTO competitions (provider_id, code, name, emblem_url) VALUES
    (2021, 'PL', 'Premier League', 'https://crests.football-data.org/PL.png'),
    (2001, 'CL', 'Champions League', 'https://crests.football-data.org/CL.png')
ON CONFLICT (provider_id) DO NOTHING;

INSERT INTO teams (provider_id, name, short_name, crest_url, club_colours) VALUES
    (61, 'Chelsea FC', 'Chelsea', 'https://crests.football-data.org/61.png', 'Royal Blue / White'),
    (63, 'Fulham FC', 'Fulham', 'https://crests.football-data.org/63.png', 'White / Black'),
    (64, 'Liverpool FC', 'Liverpool', 'https://crests.football-data.org/64.png', 'Red / White'),
    (65, 'Manchester City FC', 'Man City', 'https://crests.football-data.org/65.png', 'Sky Blue / White'),
    (341, 'Leeds United FC', 'Leeds United', 'https://crests.football-data.org/341.png', 'White / Blue'),
    (402, 'Brentford FC', 'Brentford', 'https://crests.football-data.org/402.png', 'Red / White / Black')
ON CONFLICT (provider_id) DO NOTHING;

INSERT INTO matches (
    provider_id,
    competition_id,
    home_team_id,
    away_team_id,
    kickoff_at,
    status
)
SELECT
    seed.provider_id,
    c.id,
    home.id,
    away.id,
    NOW() + seed.kickoff_delay,
    'scheduled'
FROM (
    VALUES
        (560690::BIGINT, 2021::BIGINT, 64::BIGINT, 341::BIGINT, '1 day 15 hours'::interval),
        (560689::BIGINT, 2021::BIGINT, 65::BIGINT, 61::BIGINT, '1 day 17 hours 30 minutes'::interval),
        (560691::BIGINT, 2021::BIGINT, 63::BIGINT, 402::BIGINT, '2 days 15 hours'::interval)
) AS seed (provider_id, competition_provider_id, home_provider_id, away_provider_id, kickoff_delay)
JOIN competitions c ON c.provider_id = seed.competition_provider_id
JOIN teams home ON home.provider_id = seed.home_provider_id
JOIN teams away ON away.provider_id = seed.away_provider_id
ON CONFLICT (provider_id) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM matches WHERE provider_id IN (560690, 560689, 560691);
DELETE FROM teams WHERE provider_id IN (61, 63, 64, 65, 341, 402);
DELETE FROM competitions WHERE provider_id IN (2021, 2001);
-- +goose StatementEnd
