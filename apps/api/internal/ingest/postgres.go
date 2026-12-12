package ingest

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/tumit/newsstand/apps/api/internal/articles"
	"github.com/tumit/newsstand/apps/api/internal/db"
)

// maxSlugAttempts bounds the collision retry. Needing more than a few means
// something is wrong with the feed, not that the slug needs a bigger number.
const maxSlugAttempts = 50

const slugConstraint = "articles_slug_key"

// queryer is the slice of the generated queries ingestion uses. Depending on
// the interface, rather than *db.Queries, keeps the slug-collision retry
// testable without a database.
type queryer interface {
	ListSources(ctx context.Context) ([]db.ListSourcesRow, error)
	UpsertArticle(ctx context.Context, arg db.UpsertArticleParams) (db.UpsertArticleRow, error)
}

// PostgresStore is the real Store: it upserts articles and keeps slugs unique.
type PostgresStore struct {
	queries queryer
}

// NewPostgresStore adapts generated queries to the Store interface.
func NewPostgresStore(queries queryer) *PostgresStore {
	return &PostgresStore{queries: queries}
}

// ListSources returns the configured outlets, which is also the outlet filter's
// vocabulary on the feed.
func (s *PostgresStore) ListSources(ctx context.Context) ([]Source, error) {
	rows, err := s.queries.ListSources(ctx)
	if err != nil {
		return nil, err
	}

	sources := make([]Source, 0, len(rows))
	for _, row := range rows {
		sources = append(sources, Source{
			ID:      row.ID,
			Name:    row.Name,
			Slug:    row.Slug,
			FeedURL: row.FeedUrl,
		})
	}
	return sources, nil
}

// UpsertArticle stores an article, updating it in place when the same GUID has
// been seen before. Only the slug can collide across different stories, and
// when it does the article takes the next numbered variant: the slug is written
// once, so links to a story never change.
func (s *PostgresStore) UpsertArticle(ctx context.Context, article Article) error {
	for attempt := 1; attempt <= maxSlugAttempts; attempt++ {
		image := pgtype.Text{}
		if article.ImageURL != nil {
			image = pgtype.Text{String: *article.ImageURL, Valid: true}
		}

		_, err := s.queries.UpsertArticle(ctx, db.UpsertArticleParams{
			SourceID:         article.SourceID,
			Guid:             article.GUID,
			Slug:             articles.SlugWithSuffix(article.Slug, attempt),
			Title:            article.Title,
			Summary:          article.Summary,
			SourceUrl:        article.SourceURL,
			ImageUrl:         image,
			PublishedAt:      pgtype.Timestamptz{Time: article.PublishedAt, Valid: true},
			League:           article.League,
			IsWomensFootball: article.IsWomensFootball,
		})
		if err == nil {
			return nil
		}
		if isSlugConflict(err) {
			continue
		}
		return err
	}

	return fmt.Errorf("slug %q exhausted %d attempts", article.Slug, maxSlugAttempts)
}

func isSlugConflict(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == slugConstraint
}
