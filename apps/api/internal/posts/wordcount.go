// Package posts holds the pure rules for Community posts: word count and
// reading time, slug shape, and BBCode URL validation. Nothing here touches
// HTTP, SQL, the clock, or global randomness.
package posts

import (
	"regexp"
	"strings"
	"unicode"
)

// WordsPerMinute is the reading speed used for the reading-time estimate.
const WordsPerMinute = 200

// MaxWords is the longest body a post may carry, by the shared word-count rule.
const MaxWords = 600

// MaxBodyChars is the longest body in characters, raw BBCode included.
const MaxBodyChars = 8000

// MaxTitleChars is the longest title in characters.
const MaxTitleChars = 200

func isThaiBlock(r rune) bool {
	return r >= 0x0E00 && r <= 0x0E7F
}

// isThaiBase reports whether r is a Thai base character that starts a syllable.
// Combining marks, tone marks, and Thai digits are excluded.
func isThaiBase(r rune) bool {
	switch {
	case r >= 0x0E01 && r <= 0x0E30,
		r >= 0x0E32 && r <= 0x0E33,
		r >= 0x0E40 && r <= 0x0E46,
		r >= 0x0E4F && r <= 0x0E5B:
		return true
	}
	return false
}

var tagPattern = regexp.MustCompile(`\[[^\]]*\]`)

// StripBBCode removes tag-like [ ... ] spans, replacing each with a space so
// adjacent words do not merge.
func StripBBCode(source string) string {
	return tagPattern.ReplaceAllString(source, " ")
}

// WordCount applies the shared rule to raw BBCode:
//  1. BBCode tags are stripped.
//  2. Each whitespace-separated token with at least one letter or digit
//     outside the Thai block counts as one word.
//  3. Thai base characters count as words at ceil(count / 4).
func WordCount(source string) int {
	text := StripBBCode(source)

	latinTokens := 0
	thaiBase := 0
	for _, tok := range strings.Fields(text) {
		hasNonThaiWord := false
		for _, r := range tok {
			if isThaiBase(r) {
				thaiBase++
				continue
			}
			if isThaiBlock(r) {
				continue
			}
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				hasNonThaiWord = true
			}
		}
		if hasNonThaiWord {
			latinTokens++
		}
	}

	thaiWords := (thaiBase + 3) / 4
	return latinTokens + thaiWords
}

// ReadingMinutes returns max(1, ceil(words/WordsPerMinute)) for a non-empty
// body and 0 for an empty one.
func ReadingMinutes(words int) int {
	if words <= 0 {
		return 0
	}
	minutes := (words + WordsPerMinute - 1) / WordsPerMinute
	if minutes < 1 {
		return 1
	}
	return minutes
}
