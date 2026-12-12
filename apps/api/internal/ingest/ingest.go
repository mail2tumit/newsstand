// Package ingest turns outlet RSS feeds into Articles. It knows nothing about
// HTTP serving or about Postgres: it depends on a feed Fetcher and an article
// Store, which is also the seam its tests use.
package ingest

import (
	"context"
	"fmt"
	"html"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tumit/newsstand/apps/api/internal/articles"
	"github.com/tumit/newsstand/apps/api/internal/rss"
)

const (
	// summaryLimit is how much of the outlet's description is kept. Enough to
	// judge a story, little enough to stay a pointer rather than a copy.
	summaryLimit = 300
)

// Source is a configured outlet feed.
type Source struct {
	ID      int64
	Name    string
	Slug    string
	FeedURL string
}

// Article is the stored representation of one story from one outlet.
type Article struct {
	SourceID         int64
	GUID             string
	Slug             string
	Title            string
	Summary          string
	SourceURL        string
	ImageURL         *string
	PublishedAt      time.Time
	League           string
	IsWomensFootball bool
}

// Fetcher retrieves a feed's bytes. Real use is HTTP; tests serve fixtures.
type Fetcher interface {
	Fetch(ctx context.Context, url string) ([]byte, error)
}

// Store reads the configured sources and stores articles idempotently.
type Store interface {
	ListSources(ctx context.Context) ([]Source, error)
	UpsertArticle(ctx context.Context, article Article) error
}

// Stats is the outcome for one outlet in a run.
type Stats struct {
	Source string
	Seen   int
	Stored int
	Err    error
}

// Report is the outcome of a whole run.
type Report struct {
	Sources []Stats
}

// Total is how many outlets were attempted.
func (r Report) Total() int { return len(r.Sources) }

// Failed is how many outlets failed.
func (r Report) Failed() int {
	failed := 0
	for _, s := range r.Sources {
		if s.Err != nil {
			failed++
		}
	}
	return failed
}

// Stored is how many articles were upserted across all outlets.
func (r Report) Stored() int {
	stored := 0
	for _, s := range r.Sources {
		stored += s.Stored
	}
	return stored
}

// ErrAllFailed is returned when a run attempted at least one outlet and every
// one of them failed, so a broken run is never mistaken for a quiet one.
var ErrAllFailed = fmt.Errorf("every configured feed failed")

// Syncer polls outlets and stores their stories.
type Syncer struct {
	fetcher Fetcher
	store   Store
	now     func() time.Time
}

// New builds a Syncer over the given collaborators.
func New(fetcher Fetcher, store Store) *Syncer {
	return &Syncer{
		fetcher: fetcher,
		store:   store,
		now:     func() time.Time { return time.Now().UTC() },
	}
}

// SyncSource ingests one outlet. A failure is reported rather than fatal, so a
// caller running many outlets can continue with the rest.
func (s *Syncer) SyncSource(ctx context.Context, source Source) (Stats, error) {
	stats := Stats{Source: source.Slug}

	body, err := s.fetcher.Fetch(ctx, source.FeedURL)
	if err != nil {
		stats.Err = err
		return stats, fmt.Errorf("fetch %s: %w", source.Slug, err)
	}

	feed, err := rss.Parse(body)
	if err != nil {
		stats.Err = err
		return stats, fmt.Errorf("%s: %w", source.Slug, err)
	}

	for _, item := range feed.Channel.Items {
		stats.Seen++

		article, ok := s.toArticle(source, item)
		if !ok {
			continue
		}
		if err := s.store.UpsertArticle(ctx, article); err != nil {
			stats.Err = err
			return stats, fmt.Errorf("store %s item %q: %w", source.Slug, item.GUID, err)
		}
		stats.Stored++
	}

	return stats, nil
}

// SyncAll ingests every configured outlet, isolating per-outlet failures.
func (s *Syncer) SyncAll(ctx context.Context) (Report, error) {
	sources, err := s.store.ListSources(ctx)
	if err != nil {
		return Report{}, fmt.Errorf("list sources: %w", err)
	}

	report := Report{Sources: make([]Stats, 0, len(sources))}
	for _, source := range sources {
		if err := ctx.Err(); err != nil {
			return report, err
		}

		stats, syncErr := s.SyncSource(ctx, source)
		if syncErr != nil {
			stats.Err = syncErr
		}
		report.Sources = append(report.Sources, stats)
	}

	if report.Total() > 0 && report.Failed() == report.Total() {
		return report, ErrAllFailed
	}
	return report, nil
}

// toArticle validates one feed item and normalises it into an Article. Items
// without the fields an Article needs are rejected rather than stored blank.
func (s *Syncer) toArticle(source Source, item rss.Item) (Article, bool) {
	title := strings.TrimSpace(item.Title)
	link := strings.TrimSpace(item.Link)
	guid := strings.TrimSpace(item.GUID)
	if title == "" || link == "" || guid == "" {
		return Article{}, false
	}

	summary := Summarise(item.Description)

	return Article{
		SourceID:         source.ID,
		GUID:             guid,
		Slug:             articles.Slugify(title) + "-" + source.Slug,
		Title:            title,
		Summary:          summary,
		SourceURL:        link,
		ImageURL:         item.ImageURL(),
		PublishedAt:      parsePublished(item.PubDate, s.now()),
		League:           articles.DeriveLeague(title, summary),
		IsWomensFootball: articles.IsWomensFootball(title, summary, link),
	}, true
}

// Summarise turns an outlet description into plain text of at most
// summaryLimit characters, cut at a word boundary where possible.
func Summarise(description string) string {
	text := stripTags(description)
	text = html.UnescapeString(text)
	text = strings.Join(strings.Fields(text), " ")

	if utf8.RuneCountInString(text) <= summaryLimit {
		return text
	}

	runes := []rune(text)
	cut := string(runes[:summaryLimit])
	if i := strings.LastIndex(cut, " "); i > summaryLimit/2 {
		cut = cut[:i]
	}
	return strings.TrimSpace(cut)
}

// stripTags removes HTML markup without pulling in a parser, since feed
// descriptions are short and may be plain text.
func stripTags(text string) string {
	var b strings.Builder
	inTag := false
	for _, r := range text {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
			b.WriteByte(' ')
		case !inTag:
			b.WriteRune(r)
		}
	}
	return b.String()
}

var pubDateLayouts = []string{
	time.RFC1123Z,
	time.RFC1123,
	time.RFC822Z,
	time.RFC822,
	"Mon, 2 Jan 2006 15:04:05 -0700",
	"Mon, 2 Jan 2006 15:04:05 MST",
	time.RFC3339,
	"2006-01-02 15:04:05",
	"2006-01-02",
}

// parsePublished falls back to the run time when an outlet publishes a date we
// cannot read, because losing the story is worse than a slightly wrong clock.
func parsePublished(value string, fallback time.Time) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	for _, layout := range pubDateLayouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC()
		}
	}
	return fallback
}
