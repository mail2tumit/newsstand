package articles

import "strings"

// CatchAllLeague is the label for an Article whose competition could not be
// derived. Stories are never dropped or left blank; they land here.
const CatchAllLeague = "general"

// leagueAliases is deliberately ordered: the first label whose alias appears in
// the text wins, so a story mentioning two competitions is filed under the one
// listed first. Keep this list short, readable and deterministic.
var leagueAliases = []struct {
	label   string
	aliases []string
}{
	{"champions-league", []string{"champions league", "uefa champions league", "ucl"}},
	{"europa-league", []string{"europa league", "uefa europa league"}},
	{"premier-league", []string{"premier league", "epl", "english top flight"}},
	{"la-liga", []string{"la liga", "laliga", "spanish top flight"}},
	{"serie-a", []string{"serie a", "italian top flight"}},
	{"bundesliga", []string{"bundesliga", "german top flight"}},
	{"ligue-1", []string{"ligue 1", "french top flight"}},
	{"world-cup", []string{"world cup"}},
	{"fa-cup", []string{"fa cup"}},
}

// DeriveLeague maps an Article's headline and summary onto a league label. It
// is a heuristic, and it says so: unmatched text gets CatchAllLeague.
func DeriveLeague(title, summary string) string {
	haystack := strings.ToLower(title + " " + summary)

	for _, entry := range leagueAliases {
		for _, alias := range entry.aliases {
			if containsPhrase(haystack, alias) {
				return entry.label
			}
		}
	}

	return CatchAllLeague
}

// containsPhrase reports whether haystack contains phrase at word boundaries, so
// "ucl" does not match inside "uncle".
func containsPhrase(haystack, phrase string) bool {
	for start := 0; ; {
		index := strings.Index(haystack[start:], phrase)
		if index < 0 {
			return false
		}
		begin := start + index
		end := begin + len(phrase)
		if (begin == 0 || !isSlugChar(haystack[begin-1])) &&
			(end == len(haystack) || !isSlugChar(haystack[end])) {
			return true
		}
		start = begin + 1
	}
}

func isSlugChar(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= '0' && b <= '9'
}
