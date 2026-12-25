package posts

import "testing"

func TestWordCount(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   int
	}{
		{name: "empty", source: "", want: 0},
		{name: "whitespace only", source: "   \n\n  ", want: 0},
		{name: "plain English", source: "The false nine worked", want: 4},
		{name: "BBCode tags do not count", source: "[b]bold[/b] and [i]italic[/i] text", want: 4},
		{name: "punctuation only tokens do not count", source: "— !!! ...", want: 0},
		{name: "numbers count", source: "3-0 at home", want: 3},
		{name: "Thai with no spaces uses four base chars per word", source: "สวัสดีครับ", want: 2},
		{name: "Thai under four base chars is one word", source: "ชนะ", want: 1},
		{name: "Thai inside BBCode still counts", source: "[b]สวัสดี[/b]", want: 1},
		{name: "mixed Thai and English", source: "Liverpool ชนะ 3-0", want: 3},
		{name: "list tags do not count, item text does", source: "[list][*]one[*]two[/list]", want: 2},
		{name: "numbered list tags do not count", source: "[list=1][*]one[*]two[/list]", want: 2},
		{name: "Thai combining marks do not count as base chars", source: "กั่กั่กั่กั่", want: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := WordCount(tc.source); got != tc.want {
				t.Errorf("WordCount(%q) = %d, want %d", tc.source, got, tc.want)
			}
		})
	}
}

func TestReadingMinutes(t *testing.T) {
	tests := []struct {
		words int
		want  int
	}{
		{words: 0, want: 0},
		{words: 1, want: 1},
		{words: 200, want: 1},
		{words: 201, want: 2},
		{words: 400, want: 2},
		{words: 401, want: 3},
	}
	for _, tc := range tests {
		if got := ReadingMinutes(tc.words); got != tc.want {
			t.Errorf("ReadingMinutes(%d) = %d, want %d", tc.words, got, tc.want)
		}
	}
}
