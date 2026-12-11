package ingest

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeFetcher serves fixture bytes per URL, or an error, without touching the
// network.
type fakeFetcher struct {
	bodies map[string][]byte
	errs   map[string]error
	calls  []string
}

func (f *fakeFetcher) Fetch(_ context.Context, url string) ([]byte, error) {
	f.calls = append(f.calls, url)
	if err, ok := f.errs[url]; ok {
		return nil, err
	}
	body, ok := f.bodies[url]
	if !ok {
		return nil, errors.New("no fixture for " + url)
	}
	return body, nil
}

// recordingStore is the other half of the seam: it remembers what the syncer
// asked it to store, keyed by GUID the way Postgres keys articles.
type recordingStore struct {
	articles  []Article
	byGUID    map[string]Article
	sources   []Source
	listErr   error
	upsertErr error
}

func newRecordingStore() *recordingStore {
	return &recordingStore{byGUID: map[string]Article{}}
}

func (s *recordingStore) ListSources(_ context.Context) ([]Source, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	return s.sources, nil
}

func (s *recordingStore) UpsertArticle(_ context.Context, article Article) error {
	if s.upsertErr != nil {
		return s.upsertErr
	}
	// Postgres keeps the slug written on first insert, so the fake must too:
	// identity and slug are immutable across re-polls.
	if existing, ok := s.byGUID[article.GUID]; ok {
		article.Slug = existing.Slug
	}
	s.articles = append(s.articles, article)
	s.byGUID[article.GUID] = article
	return nil
}

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return body
}

func testSource(slug string) Source {
	return Source{
		ID:      1,
		Name:    strings.ToUpper(slug[:1]) + slug[1:],
		Slug:    slug,
		FeedURL: "https://feeds.example.com/" + slug + ".xml",
	}
}

func fixedClock(t time.Time) func() time.Time {
	return func() time.Time { return t }
}

func TestSyncSourceStoresValidItems(t *testing.T) {
	fetcher := &fakeFetcher{bodies: map[string][]byte{
		"https://feeds.example.com/bbc-sport.xml": fixture(t, "bbc.xml"),
	}}
	store := newRecordingStore()
	syncer := New(fetcher, store)

	source := testSource("bbc-sport")
	stats, err := syncer.SyncSource(context.Background(), source)
	if err != nil {
		t.Fatalf("SyncSource: %v", err)
	}

	if stats.Seen != 3 {
		t.Errorf("seen = %d, want 3", stats.Seen)
	}
	if stats.Stored != 3 {
		t.Fatalf("stored = %d, want 3", stats.Stored)
	}
	if len(store.articles) != 3 {
		t.Fatalf("store received %d articles, want 3", len(store.articles))
	}

	first := store.byGUID["urn:bbc:football:111"]
	if first.Slug != "premier-league-title-race-tightens-after-weekend-of-upsets-bbc-sport" {
		t.Errorf("slug = %q", first.Slug)
	}
	if first.League != "premier-league" {
		t.Errorf("league = %q, want premier-league", first.League)
	}
	if first.ImageURL == nil || *first.ImageURL != "https://example.com/images/title-race.jpg" {
		t.Errorf("image url = %v, want the enclosure image", first.ImageURL)
	}
	if strings.Contains(first.Summary, "<") || !strings.Contains(first.Summary, "closer than it has been") {
		t.Errorf("summary was not reduced to plain text: %q", first.Summary)
	}
	if got := first.PublishedAt; !got.Equal(time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)) {
		t.Errorf("publishedAt = %s, want 2026-12-09T18:00:00Z", got)
	}

	second := store.byGUID["urn:bbc:football:222"]
	if second.League != "champions-league" {
		t.Errorf("league = %q, want champions-league", second.League)
	}
	if second.ImageURL == nil || *second.ImageURL != "https://example.com/images/draw.jpg" {
		t.Errorf("image url = %v, want the media:content image", second.ImageURL)
	}

	third := store.byGUID["urn:bbc:football:333"]
	if third.ImageURL != nil {
		t.Errorf("image url = %v, want nil when the feed supplies no image", *third.ImageURL)
	}
	if third.League != CatchAllForTest() {
		t.Errorf("league = %q, want the catch-all", third.League)
	}
}

// CatchAllForTest keeps the expectation readable without importing the articles
// package into the assertion itself.
func CatchAllForTest() string { return "general" }

func TestSyncSourceUpdatesOnRepoll(t *testing.T) {
	fetcher := &fakeFetcher{bodies: map[string][]byte{
		"https://feeds.example.com/bbc-sport.xml": fixture(t, "bbc.xml"),
	}}
	store := newRecordingStore()
	syncer := New(fetcher, store)
	source := testSource("bbc-sport")

	if _, err := syncer.SyncSource(context.Background(), source); err != nil {
		t.Fatalf("first sync: %v", err)
	}
	firstSlug := store.byGUID["urn:bbc:football:111"].Slug

	updated := strings.Replace(
		string(fixture(t, "bbc.xml")),
		"Premier League title race tightens after weekend of upsets",
		"Premier League title race tightens after a dramatic weekend",
		1,
	)
	fetcher.bodies["https://feeds.example.com/bbc-sport.xml"] = []byte(updated)

	if _, err := syncer.SyncSource(context.Background(), source); err != nil {
		t.Fatalf("second sync: %v", err)
	}

	if len(store.byGUID) != 3 {
		t.Fatalf("articles after re-poll = %d, want 3 (no duplicates)", len(store.byGUID))
	}
	after := store.byGUID["urn:bbc:football:111"]
	if !strings.Contains(after.Title, "dramatic weekend") {
		t.Errorf("title = %q, want the updated headline", after.Title)
	}
	if after.Slug != firstSlug {
		t.Errorf("slug changed on re-poll: %q -> %q", firstSlug, after.Slug)
	}
}

func TestSyncSourceRejectsIncompleteItems(t *testing.T) {
	fetcher := &fakeFetcher{bodies: map[string][]byte{
		"https://feeds.example.com/bbc-sport.xml": fixture(t, "incomplete.xml"),
	}}
	store := newRecordingStore()
	syncer := New(fetcher, store)

	stats, err := syncer.SyncSource(context.Background(), testSource("bbc-sport"))
	if err != nil {
		t.Fatalf("SyncSource: %v", err)
	}

	if stats.Seen != 3 || stats.Stored != 0 {
		t.Errorf("seen/stored = %d/%d, want 3/0", stats.Seen, stats.Stored)
	}
	if len(store.articles) != 0 {
		t.Errorf("stored %d incomplete articles, want none", len(store.articles))
	}
}

func TestSyncSourceEmptyFeed(t *testing.T) {
	fetcher := &fakeFetcher{bodies: map[string][]byte{
		"https://feeds.example.com/bbc-sport.xml": fixture(t, "empty.xml"),
	}}
	store := newRecordingStore()

	stats, err := New(fetcher, store).SyncSource(context.Background(), testSource("bbc-sport"))
	if err != nil {
		t.Fatalf("SyncSource: %v", err)
	}
	if stats.Seen != 0 || stats.Stored != 0 {
		t.Errorf("seen/stored = %d/%d, want 0/0", stats.Seen, stats.Stored)
	}
}

func TestSyncSourceMalformedFeedWritesNothing(t *testing.T) {
	fetcher := &fakeFetcher{bodies: map[string][]byte{
		"https://feeds.example.com/bbc-sport.xml": fixture(t, "malformed.xml"),
	}}
	store := newRecordingStore()

	if _, err := New(fetcher, store).SyncSource(context.Background(), testSource("bbc-sport")); err == nil {
		t.Fatal("SyncSource returned nil for malformed XML")
	}
	if len(store.articles) != 0 {
		t.Errorf("stored %d articles from a malformed feed, want none", len(store.articles))
	}
}

func TestSyncSourceFallsBackWhenDateIsUnreadable(t *testing.T) {
	body := []byte(`<?xml version="1.0"?>
<rss version="2.0"><channel><title>Odd Dates</title>
<item>
  <title>No date here</title>
  <link>https://example.com/1</link>
  <guid>urn:no-date</guid>
  <description>Still worth showing.</description>
  <pubDate>yesterday-ish</pubDate>
</item>
</channel></rss>`)

	runAt := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	store := newRecordingStore()
	syncer := New(&fakeFetcher{bodies: map[string][]byte{
		"https://feeds.example.com/bbc-sport.xml": body,
	}}, store)
	syncer.now = fixedClock(runAt)

	if _, err := syncer.SyncSource(context.Background(), testSource("bbc-sport")); err != nil {
		t.Fatalf("SyncSource: %v", err)
	}

	article := store.byGUID["urn:no-date"]
	if !article.PublishedAt.Equal(runAt) {
		t.Errorf("publishedAt = %s, want the run time %s", article.PublishedAt, runAt)
	}
}

func TestSyncAllIsolatesAFailingOutlet(t *testing.T) {
	fetcher := &fakeFetcher{
		bodies: map[string][]byte{
			"https://feeds.example.com/bbc-sport.xml": fixture(t, "bbc.xml"),
			"https://feeds.example.com/espn.xml":      fixture(t, "empty.xml"),
		},
		errs: map[string]error{
			"https://feeds.example.com/guardian.xml": errors.New("connection reset"),
		},
	}
	store := newRecordingStore()
	store.sources = []Source{
		testSource("bbc-sport"),
		{ID: 2, Name: "Guardian", Slug: "guardian", FeedURL: "https://feeds.example.com/guardian.xml"},
		{ID: 3, Name: "ESPN", Slug: "espn", FeedURL: "https://feeds.example.com/espn.xml"},
	}

	report, err := New(fetcher, store).SyncAll(context.Background())
	if err != nil {
		t.Fatalf("SyncAll: %v", err)
	}

	if report.Total() != 3 {
		t.Errorf("total = %d, want 3", report.Total())
	}
	if report.Failed() != 1 {
		t.Errorf("failed = %d, want 1", report.Failed())
	}
	if report.Stored() != 3 {
		t.Errorf("stored = %d, want 3 from the healthy outlet", report.Stored())
	}
	if len(store.byGUID) != 3 {
		t.Errorf("articles stored = %d, want 3", len(store.byGUID))
	}
}

func TestSyncAllReportsWhenEveryOutletFails(t *testing.T) {
	fetcher := &fakeFetcher{
		errs: map[string]error{
			"https://feeds.example.com/bbc-sport.xml": errors.New("timeout"),
			"https://feeds.example.com/espn.xml":      errors.New("dns failure"),
		},
	}
	store := newRecordingStore()
	store.sources = []Source{testSource("bbc-sport"), {ID: 2, Name: "ESPN", Slug: "espn", FeedURL: "https://feeds.example.com/espn.xml"}}

	report, err := New(fetcher, store).SyncAll(context.Background())
	if !errors.Is(err, ErrAllFailed) {
		t.Fatalf("err = %v, want ErrAllFailed", err)
	}
	if report.Failed() != 2 {
		t.Errorf("failed = %d, want 2", report.Failed())
	}
}

func TestSyncAllRespectsCancellation(t *testing.T) {
	fetcher := &fakeFetcher{}
	store := newRecordingStore()
	store.sources = []Source{testSource("bbc-sport"), {ID: 2, Name: "ESPN", Slug: "espn"}}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := New(fetcher, store).SyncAll(ctx); err == nil {
		t.Fatal("SyncAll returned nil after cancellation")
	}
	if len(fetcher.calls) != 0 {
		t.Errorf("fetcher was called %d times after cancellation, want 0", len(fetcher.calls))
	}
}
