package articles

import (
	"net/url"
	"strings"
)

// womensKeywords are the word-boundary phrases that mark an article whose
// core subject is women's football. Keep this list short and in sync with
// the backfill in db/migrations/00007_womens_football_filter.sql: changing
// a keyword here requires a matching backfill migration for stored rows.
var womensKeywords = []string{
	"women's",
	"women",
	"wsl",
	"lionesses",
	"uswnt",
	"frauen",
}

// IsWomensFootball reports whether an article is about women's football as
// its core subject. The feed shows men's football only, so the article
// list excludes articles classified here (see the articles queries).
//
// Classification is positive-only: an article is women's football when its
// source URL path carries a women's-section segment ("/womens", ...) or
// its headline/summary contains one of womensKeywords. No signal means the
// article is shown (fail-open): a men's story that merely mentions a wife
// or "saleswomen" must never be hidden by a stray substring.
func IsWomensFootball(title, summary, sourceURL string) bool {
	if parsed, err := url.Parse(sourceURL); err == nil {
		if strings.Contains(strings.ToLower(parsed.Path), "women") {
			return true
		}
	}

	haystack := strings.ToLower(title + " " + summary)
	haystack = strings.ReplaceAll(haystack, "’", "'")
	for _, keyword := range womensKeywords {
		if containsPhrase(haystack, keyword) {
			return true
		}
	}
	return false
}
