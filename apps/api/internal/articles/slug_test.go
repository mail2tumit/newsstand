package articles

import "testing"

func TestSlugify(t *testing.T) {
	tests := []struct {
		name     string
		headline string
		want     string
	}{
		{
			name:     "plain headline",
			headline: "Premier League title race tightens",
			want:     "premier-league-title-race-tightens",
		},
		{
			name:     "punctuation and apostrophes collapse",
			headline: "Uefa's verdict: what happens next?",
			want:     "uefa-s-verdict-what-happens-next",
		},
		{
			name:     "leading and trailing whitespace is dropped",
			headline: "   Transfer window rumours   ",
			want:     "transfer-window-rumours",
		},
		{
			name:     "digits survive",
			headline: "5 things we learned from matchday 3",
			want:     "5-things-we-learned-from-matchday-3",
		},
		{
			name:     "a headline with no usable characters falls back",
			headline: "!!! ???",
			want:     baseSlug,
		},
		{
			name:     "long headlines are truncated without a trailing hyphen",
			headline: "a very long headline that keeps going and going and going and going and going and going past the limit",
			want:     "a-very-long-headline-that-keeps-going-and-going-and-going-and-going-and-going",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Slugify(tc.headline); got != tc.want {
				t.Errorf("Slugify(%q) = %q, want %q", tc.headline, got, tc.want)
			}
		})
	}
}

func TestSlugWithSuffix(t *testing.T) {
	tests := []struct {
		attempt int
		want    string
	}{
		{attempt: 0, want: "premier-league-title-race"},
		{attempt: 1, want: "premier-league-title-race"},
		{attempt: 2, want: "premier-league-title-race-2"},
		{attempt: 10, want: "premier-league-title-race-10"},
	}

	for _, tc := range tests {
		if got := SlugWithSuffix("premier-league-title-race", tc.attempt); got != tc.want {
			t.Errorf("SlugWithSuffix(attempt %d) = %q, want %q", tc.attempt, got, tc.want)
		}
	}
}
