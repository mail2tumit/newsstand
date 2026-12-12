package config

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"
)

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

func TestValidateProductionDoesNotEchoRawValue(t *testing.T) {
	raw := "https://user:hunter2@newsstand.example.com"
	t.Setenv("APP_ENV", "production")
	t.Setenv("WEB_ORIGIN", raw)
	t.Setenv("TURNSTILE_SECRET_KEY", "secret")
	err := LoadAuth().ValidateProduction()
	if err == nil {
		t.Fatalf("ValidateProduction() = nil, want error for userinfo WEB_ORIGIN")
	}
	if strings.Contains(err.Error(), "hunter2") || strings.Contains(err.Error(), raw) || strings.Contains(err.Error(), "localhost") {
		t.Fatalf("ValidateProduction() error echoes raw/fallback value: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "WEB_ORIGIN") {
		t.Fatalf("ValidateProduction() error = %q, want WEB_ORIGIN failure class", err.Error())
	}
}

func TestWebOriginWarningDoesNotEchoRawValue(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	t.Setenv("WEB_ORIGIN", "https://user:hunter2@newsstand.example.com/app")
	_ = webOrigin()
	if strings.Contains(buf.String(), "hunter2") {
		t.Fatalf("webOrigin warning echoes raw value: %q", buf.String())
	}
}

func TestValidateProduction(t *testing.T) {
	cases := []struct {
		name          string
		appEnv        string
		webOrigin     string
		turnstile     string
		wantErrSubstr string
	}{
		{"production unset web origin", "production", "", "secret", "WEB_ORIGIN"},
		{"production empty web origin", "production", "   ", "secret", "WEB_ORIGIN"},
		{"production http web origin", "production", "http://newsstand.example.com", "secret", "WEB_ORIGIN"},
		{"production localhost http", "production", "http://localhost:3000", "secret", "WEB_ORIGIN"},
		{"production localhost https", "production", "https://localhost:3000", "secret", "WEB_ORIGIN"},
		{"production localhost trailing dot", "production", "https://localhost.:3000", "secret", "WEB_ORIGIN"},
		{"production loopback ip", "production", "https://127.0.0.1:3000", "secret", "WEB_ORIGIN"},
		{"production loopback ip trailing dot", "production", "https://127.0.0.1.:3000", "secret", "WEB_ORIGIN"},
		{"production path rejected", "production", "https://newsstand.example.com/app", "secret", "WEB_ORIGIN"},
		{"production query rejected", "production", "https://newsstand.example.com?x=1", "secret", "WEB_ORIGIN"},
		{"production fragment rejected", "production", "https://newsstand.example.com#frag", "secret", "WEB_ORIGIN"},
		{"production userinfo rejected", "production", "https://user@newsstand.example.com", "secret", "WEB_ORIGIN"},
		{"production no scheme rejected", "production", "newsstand.example.com", "secret", "WEB_ORIGIN"},
		{"production ftp rejected", "production", "ftp://newsstand.example.com", "secret", "WEB_ORIGIN"},
		{"production missing turnstile", "production", "https://newsstand.example.com", "", "TURNSTILE_SECRET_KEY"},
		{"production blank turnstile", "production", "https://newsstand.example.com", "   ", "TURNSTILE_SECRET_KEY"},
		{"production valid", "production", "https://newsstand.example.com", "secret", ""},
		{"production valid with port and slash", "production", "https://newsstand.example.com:8443/", "secret", ""},
		{"non-production unset defaults", "development", "", "", ""},
		{"non-production http localhost", "development", "http://localhost:3000", "", ""},
		{"non-production invalid falls back", "development", "https://newsstand.example.com/app", "", ""},
		{"non-production missing turnstile", "", "https://newsstand.example.com", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tc.appEnv)
			t.Setenv("WEB_ORIGIN", tc.webOrigin)
			t.Setenv("TURNSTILE_SECRET_KEY", tc.turnstile)
			cfg := LoadAuth()
			err := cfg.ValidateProduction()
			if tc.wantErrSubstr == "" {
				if err != nil {
					t.Fatalf("ValidateProduction() error = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("ValidateProduction() error = nil, want substring %q", tc.wantErrSubstr)
			}
			if !strings.Contains(err.Error(), tc.wantErrSubstr) {
				t.Fatalf("ValidateProduction() error = %q, want substring %q", err.Error(), tc.wantErrSubstr)
			}
		})
	}
}
