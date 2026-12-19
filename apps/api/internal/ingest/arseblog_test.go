package ingest

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestSyncSourceArseblogUsesDescriptionImage(t *testing.T) {
	fetcher := &fakeFetcher{bodies: map[string][]byte{
		"https://arseblog.com/feed/": fixture(t, "arseblog.xml"),
	}}
	store := newRecordingStore()
	syncer := New(fetcher, store)
	syncer.now = fixedClock(time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC))

	source := Source{
		ID:      9,
		Name:    "Arseblog",
		Slug:    "arseblog",
		FeedURL: "https://arseblog.com/feed/",
	}
	stats, err := syncer.SyncSource(context.Background(), source)
	if err != nil {
		t.Fatalf("SyncSource: %v", err)
	}
	if stats.Seen != 2 || stats.Stored != 2 {
		t.Fatalf("stats = seen %d stored %d, want 2 and 2", stats.Seen, stats.Stored)
	}

	first := store.byGUID["https://arseblog.com/?p=50424"]
	if first.Slug != "friday-stuff-january-options-arteta-s-7-up-arseblog" {
		t.Errorf("slug = %q", first.Slug)
	}
	wantImage := "https://arseblog.com/wp-content/uploads/2026/12/Screenshot-2026-12-18-at-07.17.57.webp"
	if first.ImageURL == nil || *first.ImageURL != wantImage {
		t.Errorf("image url = %v, want %s", first.ImageURL, wantImage)
	}
	if strings.Contains(first.Summary, "<") || !strings.Contains(first.Summary, "January options") {
		t.Errorf("summary should be plain text: %q", first.Summary)
	}
	if !first.PublishedAt.Equal(time.Date(2026, 12, 18, 7, 22, 5, 0, time.UTC)) {
		t.Errorf("publishedAt = %s", first.PublishedAt)
	}

	second := store.byGUID["https://arseblog.com/?p=50415"]
	wantAudioPostImage := "https://arseblog.com/wp-content/uploads/2026/12/903.webp"
	if second.ImageURL == nil || *second.ImageURL != wantAudioPostImage {
		t.Errorf("image url = %v, want %s", second.ImageURL, wantAudioPostImage)
	}
}
