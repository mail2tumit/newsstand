package articles

import "testing"

func TestDeriveLeague(t *testing.T) {
	tests := []struct {
		name    string
		title   string
		summary string
		want    string
	}{
		{
			name:    "alias hit in the headline",
			title:   "Premier League title race tightens",
			summary: "Two defeats for the top two.",
			want:    "premier-league",
		},
		{
			name:    "alias hit in the summary",
			title:   "A weekend to remember",
			summary: "The Champions League draw leaves the tie level.",
			want:    "champions-league",
		},
		{
			name:    "case and whitespace do not matter",
			title:   "  EPL  round-up",
			summary: "",
			want:    "premier-league",
		},
		{
			name:    "first matching alias wins",
			title:   "Champions League final follows Premier League drama",
			summary: "",
			want:    "champions-league",
		},
		{
			name:    "no match lands in the catch-all",
			title:   "Transfer window rumours",
			summary: "Clubs weigh late moves.",
			want:    CatchAllLeague,
		},
		{
			name:    "an alias only matches at word boundaries",
			title:   "My uncle plays Sunday football",
			summary: "",
			want:    CatchAllLeague,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := DeriveLeague(tc.title, tc.summary); got != tc.want {
				t.Errorf("DeriveLeague(%q, %q) = %q, want %q", tc.title, tc.summary, got, tc.want)
			}
		})
	}
}
