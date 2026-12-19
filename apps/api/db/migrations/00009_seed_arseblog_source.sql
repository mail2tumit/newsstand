-- +goose Up
-- +goose StatementBegin
INSERT INTO sources (slug, name, feed_url)
VALUES ('arseblog', 'Arseblog', 'https://arseblog.com/feed/')
ON CONFLICT (slug) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM sources WHERE slug = 'arseblog';
-- +goose StatementEnd
