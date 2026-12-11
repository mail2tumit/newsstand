package ingest

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/tumit/newsstand/apps/api/internal/db"
)

// stubQueries reports a slug conflict for its first failures calls and records
// every slug it was asked to store.
type stubQueries struct {
	failures int
	attempts []string
}

func (q *stubQueries) ListSources(context.Context) ([]db.ListSourcesRow, error) {
	return nil, nil
}

func (q *stubQueries) UpsertArticle(_ context.Context, arg db.UpsertArticleParams) (db.UpsertArticleRow, error) {
	q.attempts = append(q.attempts, arg.Slug)
	if len(q.attempts) <= q.failures {
		return db.UpsertArticleRow{}, &pgconn.PgError{
			Code:           "23505",
			ConstraintName: slugConstraint,
		}
	}
	return db.UpsertArticleRow{ID: int64(len(q.attempts)), Slug: arg.Slug}, nil
}

func TestUpsertArticleRetriesSlugCollisions(t *testing.T) {
	queries := &stubQueries{failures: 2}
	store := &PostgresStore{queries: queries}

	if err := store.UpsertArticle(context.Background(), Article{Slug: "same-headline"}); err != nil {
		t.Fatalf("UpsertArticle: %v", err)
	}

	want := []string{"same-headline", "same-headline-2", "same-headline-3"}
	if fmt.Sprint(queries.attempts) != fmt.Sprint(want) {
		t.Errorf("attempted slugs = %v, want %v", queries.attempts, want)
	}
}

func TestUpsertArticleStopsAfterMaxSlugAttempts(t *testing.T) {
	queries := &stubQueries{failures: maxSlugAttempts}
	store := &PostgresStore{queries: queries}

	err := store.UpsertArticle(context.Background(), Article{Slug: "contended"})
	if err == nil {
		t.Fatal("UpsertArticle returned nil when every attempt collided")
	}
	if len(queries.attempts) != maxSlugAttempts {
		t.Errorf("attempts = %d, want %d", len(queries.attempts), maxSlugAttempts)
	}
}

// otherFailureQueries fails with an error that is not a slug conflict.
type otherFailureQueries struct {
	calls int
}

func (q *otherFailureQueries) ListSources(context.Context) ([]db.ListSourcesRow, error) {
	return nil, nil
}

func (q *otherFailureQueries) UpsertArticle(context.Context, db.UpsertArticleParams) (db.UpsertArticleRow, error) {
	q.calls++
	return db.UpsertArticleRow{}, errors.New("connection reset")
}

func TestUpsertArticleDoesNotRetryOtherFailures(t *testing.T) {
	queries := &otherFailureQueries{}
	store := &PostgresStore{queries: queries}

	if err := store.UpsertArticle(context.Background(), Article{Slug: "fine"}); err == nil {
		t.Fatal("UpsertArticle returned nil for a failed insert")
	}
	if queries.calls != 1 {
		t.Errorf("calls = %d, want 1 (only slug collisions are retried)", queries.calls)
	}
}
