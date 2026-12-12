package config

import "testing"

func TestWebOrigin(t *testing.T) {
	cases := []struct {
		name string
		env  string
		want string
	}{
		{"unset defaults", "", DefaultWebOrigin},
		{"custom https", "https://newsstand.example.com", "https://newsstand.example.com"},
		{"custom http with port", "http://localhost:3000", "http://localhost:3000"},
		{"trailing slash trimmed", "https://newsstand.example.com/", "https://newsstand.example.com"},
		{"surrounding whitespace trimmed", "  https://newsstand.example.com  ", "https://newsstand.example.com"},
		{"path rejected", "https://newsstand.example.com/app", DefaultWebOrigin},
		{"query rejected", "https://newsstand.example.com?x=1", DefaultWebOrigin},
		{"bare question mark rejected", "https://newsstand.example.com?", DefaultWebOrigin},
		{"fragment rejected", "https://newsstand.example.com#frag", DefaultWebOrigin},
		{"scheme-relative rejected", "//newsstand.example.com", DefaultWebOrigin},
		{"non-http scheme rejected", "ftp://newsstand.example.com", DefaultWebOrigin},
		{"userinfo rejected", "https://user@newsstand.example.com", DefaultWebOrigin},
		{"no scheme rejected", "newsstand.example.com", DefaultWebOrigin},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("WEB_ORIGIN", tc.env)
			if got := webOrigin(); got != tc.want {
				t.Fatalf("webOrigin() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWebOriginProductionUnsetStillDefaults(t *testing.T) {
	// Unset in production returns the default (with a startup warning);
	// the value itself must not change based on APP_ENV.
	t.Setenv("WEB_ORIGIN", "")
	t.Setenv("APP_ENV", "production")
	if got := webOrigin(); got != DefaultWebOrigin {
		t.Fatalf("webOrigin() = %q, want %q", got, DefaultWebOrigin)
	}
}
