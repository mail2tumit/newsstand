package footballdata

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return body
}

// newTestClient wires the client to an httptest server, the way the sync wires
// it to the real provider.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return New(Config{
		BaseURL: server.URL + "/v4",
		Token:   "test-token",
		Timeout: 2 * time.Second,
	}, server.Client())
}

func TestCompetitionsSendsAuthAndDecodes(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/v4/competitions" {
			t.Errorf("path = %s, want /v4/competitions", r.URL.Path)
		}
		if got := r.Header.Get("X-Auth-Token"); got != "test-token" {
			t.Errorf("X-Auth-Token = %q, want test-token", got)
		}
		if got := r.Header.Get("User-Agent"); got == "" {
			t.Error("User-Agent header is empty")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture(t, "competitions.json"))
	})

	competitions, err := client.Competitions(context.Background())
	if err != nil {
		t.Fatalf("Competitions: %v", err)
	}
	if len(competitions) != 2 {
		t.Fatalf("competitions = %d, want 2", len(competitions))
	}

	pl := competitions[0]
	if pl.ID != 2021 || pl.Code != "PL" || pl.Name != "Premier League" {
		t.Errorf("first competition = %+v, want PL 2021 Premier League", pl)
	}
	if pl.Emblem != "https://crests.football-data.org/PL.png" {
		t.Errorf("emblem = %q", pl.Emblem)
	}
	if competitions[1].Code != "CL" {
		t.Errorf("second competition code = %q, want CL", competitions[1].Code)
	}
}

func TestMatchesSendsWindowAndDecodes(t *testing.T) {
	from := time.Date(2026, 12, 8, 21, 45, 0, 0, time.UTC)
	to := time.Date(2026, 12, 25, 4, 0, 0, 0, time.UTC)

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v4/competitions/PL/matches" {
			t.Errorf("path = %s, want /v4/competitions/PL/matches", r.URL.Path)
		}
		query := r.URL.Query()
		if got := query.Get("dateFrom"); got != "2026-12-08" {
			t.Errorf("dateFrom = %q, want 2026-12-08", got)
		}
		if got := query.Get("dateTo"); got != "2026-12-25" {
			t.Errorf("dateTo = %q, want 2026-12-25", got)
		}
		if got := r.Header.Get("X-Auth-Token"); got != "test-token" {
			t.Errorf("X-Auth-Token = %q, want test-token", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture(t, "matches.json"))
	})

	matches, err := client.Matches(context.Background(), "pl", from, to)
	if err != nil {
		t.Fatalf("Matches: %v", err)
	}
	if len(matches) != 2 {
		t.Fatalf("matches = %d, want 2", len(matches))
	}

	finished := matches[0]
	if finished.ID != 560690 {
		t.Errorf("id = %d, want 560690", finished.ID)
	}
	if want := time.Date(2026, 12, 13, 15, 0, 0, 0, time.UTC); !finished.UTCDate.Equal(want) {
		t.Errorf("utcDate = %s, want %s", finished.UTCDate, want)
	}
	if finished.Status != "FINISHED" {
		t.Errorf("status = %q, want FINISHED", finished.Status)
	}
	if finished.HomeTeam.ID != 64 || finished.HomeTeam.Name != "Liverpool FC" {
		t.Errorf("home team = %+v", finished.HomeTeam)
	}
	if finished.HomeTeam.ShortName != "Liverpool" || finished.HomeTeam.ClubColors != "Red / White" {
		t.Errorf("home team short name/colours = %+v", finished.HomeTeam)
	}
	if finished.AwayTeam.ID != 341 || finished.AwayTeam.Crest != "https://crests.football-data.org/341.png" {
		t.Errorf("away team = %+v", finished.AwayTeam)
	}
	if finished.Score.FullTime.Home == nil || *finished.Score.FullTime.Home != 2 {
		t.Errorf("home score = %v, want 2", finished.Score.FullTime.Home)
	}
	if finished.Score.FullTime.Away == nil || *finished.Score.FullTime.Away != 1 {
		t.Errorf("away score = %v, want 1", finished.Score.FullTime.Away)
	}

	scheduled := matches[1]
	if scheduled.Status != "TIMED" {
		t.Errorf("status = %q, want TIMED", scheduled.Status)
	}
	if scheduled.Score.FullTime.Home != nil || scheduled.Score.FullTime.Away != nil {
		t.Errorf("score = %v-%v, want nil-nil", scheduled.Score.FullTime.Home, scheduled.Score.FullTime.Away)
	}
}

// The provider treats dateFrom and dateTo as inclusive UTC calendar dates, so
// the client must pass the caller's bounds through without shifting either
// side: a late-evening instant still means that whole UTC day.
func TestMatchesKeepsInclusiveDateBounds(t *testing.T) {
	ict := time.FixedZone("ICT", 7*60*60)
	from := time.Date(2026, 12, 8, 23, 30, 0, 0, ict) // 2026-12-08T16:30Z
	to := time.Date(2026, 12, 25, 23, 59, 0, 0, ict)  // 2026-12-25T16:59Z

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if got := query.Get("dateFrom"); got != "2026-12-08" {
			t.Errorf("dateFrom = %q, want 2026-12-08", got)
		}
		if got := query.Get("dateTo"); got != "2026-12-25" {
			t.Errorf("dateTo = %q, want 2026-12-25", got)
		}
		_, _ = w.Write([]byte(`{"matches": []}`))
	})

	if _, err := client.Matches(context.Background(), "PL", from, to); err != nil {
		t.Fatalf("Matches: %v", err)
	}

	// A single-day window is valid: the provider includes the whole day.
	sameDay := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("dateFrom") != "2026-12-08" || query.Get("dateTo") != "2026-12-08" {
			t.Errorf("single-day window = %q to %q", query.Get("dateFrom"), query.Get("dateTo"))
		}
		_, _ = w.Write([]byte(`{"matches": []}`))
	})
	if _, err := sameDay.Matches(
		context.Background(),
		"PL",
		time.Date(2026, 12, 8, 22, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 8, 23, 0, 0, 0, time.UTC),
	); err != nil {
		t.Fatalf("Matches for a same-day window: %v", err)
	}
}

func TestMatchesRejectsAnEmptyOrBackwardsWindow(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("the provider was called for an invalid window")
	})

	if _, err := client.Matches(context.Background(), "PL", time.Time{}, time.Now()); err == nil {
		t.Error("Matches accepted a missing lower bound")
	}
	if _, err := client.Matches(context.Background(), "", time.Now(), time.Now()); err == nil {
		t.Error("Matches accepted an empty competition code")
	}
	if _, err := client.Matches(
		context.Background(),
		"PL",
		time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC),
	); err == nil {
		t.Error("Matches accepted a window that ends before it starts")
	}
}

func TestMatchesMapsHTTPErrors(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		wantErr error
	}{
		{"rate limited", http.StatusTooManyRequests, `{"message":"You reached your request limit."}`, ErrRateLimited},
		{"forbidden", http.StatusForbidden, `{"message":"restricted resource"}`, ErrRateLimited},
		{"server error", http.StatusServiceUnavailable, "upstream down", ErrUpstream},
		{"unknown competition", http.StatusNotFound, `{"message":"not found"}`, ErrUnexpectedStatus},
	}

	from := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			})

			_, err := client.Matches(context.Background(), "PL", from, to)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}

			var httpErr *HTTPError
			if !errors.As(err, &httpErr) {
				t.Fatalf("err = %v, want an *HTTPError", err)
			}
			if httpErr.StatusCode != tc.status {
				t.Errorf("status = %d, want %d", httpErr.StatusCode, tc.status)
			}
		})
	}
}

func TestCompetitionsMapsMalformedBody(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"competitions": [`))
	})

	_, err := client.Competitions(context.Background())
	if !errors.Is(err, ErrDecode) {
		t.Fatalf("err = %v, want ErrDecode", err)
	}
}

func TestRequestHonoursCancellation(t *testing.T) {
	called := false
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		called = true
		_, _ = w.Write([]byte(`{"competitions": []}`))
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.Competitions(ctx)
	if err == nil {
		t.Fatal("Competitions returned nil after cancellation")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if called {
		t.Error("the provider was called after cancellation, want no request")
	}
}

func TestRequestHonoursTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		_, _ = w.Write([]byte(`{"competitions": []}`))
	}))
	t.Cleanup(server.Close)

	client := New(Config{
		BaseURL: server.URL,
		Token:   "test-token",
		Timeout: 10 * time.Millisecond,
	}, server.Client())

	_, err := client.Competitions(context.Background())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
}
