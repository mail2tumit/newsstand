package articles

import "testing"

func TestIsWomensFootball(t *testing.T) {
	tests := []struct {
		name      string
		title     string
		summary   string
		sourceURL string
		want      bool
	}{
		{name: "lionesses squad", title: "Lionesses name squad for Euro 2026", summary: "England women squad announced.", want: true},
		{name: "wsl result", title: "WSL: Arsenal Women beat Chelsea Women 2-0", want: true},
		{name: "uswnt roster", title: "USWNT roster announced for summer friendlies", want: true},
		{name: "curly apostrophe", title: "Women’s Super League: City held by United", want: true},
		{name: "url path women's section", title: "Match report: Reds held at home", sourceURL: "https://www.theguardian.com/football/womens-football-blog/2026/jun/01/report", want: true},
		{name: "url path plain football", title: "Match report: Reds held at home", sourceURL: "https://www.bbc.co.uk/sport/football/12345", want: false},
		{name: "men's league story", title: "Premier League: Arsenal beat Chelsea 2-0", summary: "Late winner seals derby.", want: false},
		{name: "men's story mentions wife", title: "Striker credits wife for career turnaround", summary: "He says her support changed everything this season.", want: false},
		{name: "substring not a word", title: "Saleswomen lead retail football cup team photo", want: false},
		{name: "empty signals", title: "Transfer latest: window round-up", sourceURL: "https://www.espn.com/soccer/story/_/id/1", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsWomensFootball(tc.title, tc.summary, tc.sourceURL); got != tc.want {
				t.Errorf("IsWomensFootball(%q, %q, %q) = %v, want %v", tc.title, tc.summary, tc.sourceURL, got, tc.want)
			}
		})
	}
}
