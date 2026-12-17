package posts

import (
	"bytes"
	"strings"
	"testing"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{name: "plain title", title: "Derby day from the Kop", want: "derby-day-from-the-kop"},
		{name: "punctuation collapses", title: "Why the false nine worked — again?", want: "why-the-false-nine-worked-again"},
		{name: "leading and trailing spaces dropped", title: "   Five-a-side lessons   ", want: "five-a-side-lessons"},
		{name: "Thai-only title falls back", title: "สวัสดีครับ", want: "post"},
		{name: "punctuation-only title falls back", title: "!!! ???", want: "post"},
		{name: "long title is truncated under the cap", title: "a very long title that keeps going and going and going and going and going and going past the limit", want: "a-very-long-title-that-keeps-going-and-going-and-going-and"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Slugify(tc.title)
			if got != tc.want {
				t.Errorf("Slugify(%q) = %q, want %q", tc.title, got, tc.want)
			}
			if len(got) > maxSlugLength {
				t.Errorf("slug %q is longer than %d", got, maxSlugLength)
			}
			if strings.HasPrefix(got, "-") || strings.HasSuffix(got, "-") {
				t.Errorf("slug %q has a dangling hyphen", got)
			}
		})
	}
}

func TestRandomSuffix(t *testing.T) {
	suffix, err := RandomSuffix(bytes.NewReader([]byte{0, 0, 0, 0}))
	if err != nil {
		t.Fatalf("RandomSuffix: %v", err)
	}
	if suffix != "aaaaaa" {
		t.Errorf("suffix for zero bytes = %q, want aaaaaa", suffix)
	}
	if len(suffix) != suffixLength {
		t.Errorf("suffix length = %d, want %d", len(suffix), suffixLength)
	}
	for _, r := range suffix {
		if !(r >= 'a' && r <= 'z') && !(r >= '2' && r <= '7') {
			t.Errorf("suffix %q is not lowercase base32", suffix)
		}
	}

	other, err := RandomSuffix(bytes.NewReader([]byte{1, 2, 3, 4}))
	if err != nil {
		t.Fatalf("RandomSuffix: %v", err)
	}
	if other == suffix {
		t.Errorf("different random input produced the same suffix %q", other)
	}
}

func TestSlugWithSuffix(t *testing.T) {
	if got := SlugWithSuffix("derby-day", "a3f9k2"); got != "derby-day-a3f9k2" {
		t.Errorf("SlugWithSuffix = %q", got)
	}
	if got := SlugWithSuffix("post", "abc234"); got != "post-abc234" {
		t.Errorf("fallback with suffix = %q", got)
	}
}
