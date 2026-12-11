// Package articles holds rules about the shape of an Article that are not
// tied to HTTP, SQL or any one process.
package articles

import (
	"strings"
	"unicode"
)

const (
	maxSlugLength = 80
	baseSlug      = "article"
)

// Slugify turns a headline into a URL-safe slug: lowercase ASCII letters and
// digits, single hyphens between words, and nothing else. Headlines that
// reduce to nothing become the fallback slug so an article always has one.
func Slugify(headline string) string {
	var b strings.Builder
	lastWasHyphen := true // drops leading separators

	for _, r := range strings.ToLower(headline) {
		switch {
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			if b.Len() >= maxSlugLength {
				return truncateAtWord(b.String())
			}
			b.WriteRune(r)
			lastWasHyphen = false
		case !lastWasHyphen:
			b.WriteByte('-')
			lastWasHyphen = true
		}
	}

	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		return baseSlug
	}
	return slug
}

// SlugWithSuffix returns the slug for the given collision attempt. The first
// attempt keeps the bare slug; later attempts append a counter, so a second
// headline that slugifies the same way becomes "<slug>-2".
func SlugWithSuffix(slug string, attempt int) string {
	if attempt <= 1 {
		return slug
	}
	return slug + "-" + itoa(attempt)
}

// truncateAtWord drops a partially cut trailing word so a truncated slug never
// ends mid-word.
func truncateAtWord(slug string) string {
	slug = strings.Trim(slug, "-")
	if i := strings.LastIndex(slug, "-"); i > 0 {
		return slug[:i]
	}
	return slug
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
