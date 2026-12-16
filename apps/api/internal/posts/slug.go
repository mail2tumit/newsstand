package posts

import (
	"encoding/base32"
	"io"
	"strings"
	"unicode"
)

const (
	maxSlugLength = 60
	baseSlug      = "post"
	suffixLength  = 6
)

var suffixEncoding = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)

// Slugify turns a title into a URL-safe slug: lowercase ASCII letters and
// digits, single hyphens, at most 60 characters. Titles with no usable
// characters (for example a Thai-only title) become "post".
func Slugify(title string) string {
	var b strings.Builder
	lastWasHyphen := true // drops leading separators

	for _, r := range strings.ToLower(title) {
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

// RandomSuffix reads 4 bytes from r and returns the first 6 lowercase base32
// characters. The random source is injected so callers (and tests) decide
// where the entropy comes from.
func RandomSuffix(r io.Reader) (string, error) {
	var buf [4]byte
	if _, err := io.ReadFull(r, buf[:]); err != nil {
		return "", err
	}
	encoded := suffixEncoding.EncodeToString(buf[:])
	if len(encoded) < suffixLength {
		return encoded, nil
	}
	return encoded[:suffixLength], nil
}

// SlugWithSuffix appends a hyphen and the collision suffix to a base slug.
func SlugWithSuffix(slug, suffix string) string {
	return slug + "-" + suffix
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
