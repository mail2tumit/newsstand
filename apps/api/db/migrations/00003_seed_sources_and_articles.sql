-- +goose Up
-- +goose StatementBegin
INSERT INTO sources (slug, name, feed_url) VALUES
    ('bbc-sport', 'BBC Sport', 'https://feeds.bbci.co.uk/sport/football/rss.xml'),
    ('espn', 'ESPN', 'https://www.espn.com/espn/rss/soccer/news'),
    ('guardian', 'The Guardian', 'https://www.theguardian.com/football/rss')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO articles (source_id, guid, slug, title, summary, source_url, image_url, published_at, league)
SELECT
    s.id,
    seed.guid,
    seed.slug,
    seed.title,
    seed.summary,
    seed.source_url,
    seed.image_url,
    NOW() - (seed.age_hours || ' hours')::interval,
    seed.league
FROM (
    VALUES
        ('bbc-sport', 'seed-bbc-1', 'premier-league-title-race-tightens-bbc-sport',
         'Premier League title race tightens after weekend of upsets',
         'Two defeats for the top two leave the table closer than it has been all season, with six points now separating the leading pack.',
         'https://www.bbc.co.uk/sport/football/seed-1', NULL::TEXT, 2, 'premier-league'),
        ('bbc-sport', 'seed-bbc-2', 'champions-league-draw-sets-up-second-leg-bbc-sport',
         'Champions League draw sets up a nervous second leg',
         'A late equaliser leaves the tie level going into the return fixture, and both managers agree the next ninety minutes will decide it.',
         'https://www.bbc.co.uk/sport/football/seed-2',
         'https://images.unsplash.com/photo-1522778119026-d647f0596c20?w=800', 6, 'champions-league'),
        ('espn', 'seed-espn-1', 'transfer-window-rumours-espn',
         'Transfer window rumours: the deals still on the table',
         'Clubs across Europe are still working on late moves, with one Premier League side weighing a loan for a forward who has barely featured.',
         'https://www.espn.com/soccer/seed-1',
         'https://images.unsplash.com/photo-1508098682722-e99c43a406b2?w=800', 9, 'premier-league'),
        ('espn', 'seed-espn-2', 'world-cup-qualifying-round-up-espn',
         'World Cup qualifying round-up: who is through and who is not',
         'A handful of nations booked their places overnight, while two traditional powers now need results in the final round of fixtures.',
         'https://www.espn.com/soccer/seed-2', NULL::TEXT, 14, 'general'),
        ('guardian', 'seed-guardian-1', 'tactical-shift-behind-the-clean-sheets-guardian',
         'The tactical shift behind a run of clean sheets',
         'A back three that becomes a five in possession has quietly turned a leaky defence into the meanest in the division.',
         'https://www.theguardian.com/football/seed-1',
         'https://images.unsplash.com/photo-1517466787929-bc90951d0974?w=800', 20, 'premier-league'),
        ('guardian', 'seed-guardian-2', 'champions-league-final-venue-announced-guardian',
         'Champions League final venue confirmed for next season',
         'Uefa has confirmed the stadium that will host the final, ending months of speculation about capacity and travel arrangements.',
         'https://www.theguardian.com/football/seed-2', NULL::TEXT, 26, 'champions-league')
) AS seed (source_slug, guid, slug, title, summary, source_url, image_url, age_hours, league)
JOIN sources s ON s.slug = seed.source_slug
ON CONFLICT (source_id, guid) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM articles WHERE guid LIKE 'seed-%';
-- +goose StatementEnd
