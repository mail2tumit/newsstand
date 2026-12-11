// Package footballdata is a small client for the parts of football-data.org the
// match sync needs. It is worker-only: the API token is passed into New, is
// never read from the environment here, and never leaves an outgoing request.
//
// It deliberately mirrors provider shapes rather than the database models, so
// mapping stored rows stays the sync's job.
package footballdata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the provider's v4 API root.
	DefaultBaseURL = "https://api.football-data.org/v4"

	// DefaultTimeout bounds one request end to end.
	DefaultTimeout = 15 * time.Second

	// maxResponseBytes keeps a runaway response from being read into memory.
	maxResponseBytes = 10 << 20

	// isoDate is the provider's date parameter format.
	isoDate = "2006-01-02"
)

var (
	// ErrRateLimited means the request budget is exhausted (HTTP 429 or 403).
	// Callers should back off rather than retry immediately.
	ErrRateLimited = errors.New("football-data request budget exhausted")

	// ErrUpstream means the provider failed (HTTP 5xx).
	ErrUpstream = errors.New("football-data server error")

	// ErrUnexpectedStatus means the provider answered with a status this client
	// does not handle, such as a 404 for an unknown competition.
	ErrUnexpectedStatus = errors.New("football-data returned an unexpected status")

	// ErrDecode means a successful response was not the JSON we expect.
	ErrDecode = errors.New("football-data response could not be decoded")
)

// Config configures a Client. BaseURL and Timeout fall back to their defaults
// when empty or non-positive.
type Config struct {
	BaseURL string
	Token   string
	Timeout time.Duration
}

// Competition is one competition as the provider describes it.
type Competition struct {
	ID     int64  `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Emblem string `json:"emblem"`
}

// Team is one side of a fixture as the provider describes it.
type Team struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	ShortName  string `json:"shortName"`
	Crest      string `json:"crest"`
	ClubColors string `json:"clubColors"`
}

// ScoreSide holds the goals for one side. Nil means the provider has no score
// yet, which is different from a 0-0.
type ScoreSide struct {
	Home *int `json:"home"`
	Away *int `json:"away"`
}

// Score is the score block of a match. Only the full-time result is stored.
type Score struct {
	FullTime ScoreSide `json:"fullTime"`
}

// Match is one fixture as the provider describes it.
type Match struct {
	ID       int64     `json:"id"`
	UTCDate  time.Time `json:"utcDate"`
	Status   string    `json:"status"`
	HomeTeam Team      `json:"homeTeam"`
	AwayTeam Team      `json:"awayTeam"`
	Score    Score     `json:"score"`
}

// HTTPError is a non-200 provider response. Unwrap maps it onto
// ErrRateLimited, ErrUpstream, or ErrUnexpectedStatus.
type HTTPError struct {
	StatusCode int
	URL        string
	Body       string
}

func (e *HTTPError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("get %s: unexpected status %d", e.URL, e.StatusCode)
	}
	return fmt.Sprintf("get %s: unexpected status %d: %s", e.URL, e.StatusCode, e.Body)
}

// Unwrap exposes the category the caller can act on.
func (e *HTTPError) Unwrap() error {
	switch {
	case e.StatusCode == http.StatusTooManyRequests, e.StatusCode == http.StatusForbidden:
		return ErrRateLimited
	case e.StatusCode >= http.StatusInternalServerError:
		return ErrUpstream
	default:
		return ErrUnexpectedStatus
	}
}

// Client talks to the provider over an injected *http.Client.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
	timeout time.Duration
}

// New builds a Client. A nil httpClient uses http.DefaultClient.
func New(cfg Config, httpClient *http.Client) *Client {
	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	return &Client{
		baseURL: baseURL,
		token:   cfg.Token,
		http:    httpClient,
		timeout: timeout,
	}
}

type competitionsResponse struct {
	Competitions []Competition `json:"competitions"`
}

type matchesResponse struct {
	Matches []Match `json:"matches"`
}

// Competitions lists every competition the token can see.
func (c *Client) Competitions(ctx context.Context) ([]Competition, error) {
	var payload competitionsResponse
	if err := c.do(ctx, "/competitions", nil, &payload); err != nil {
		return nil, err
	}
	if payload.Competitions == nil {
		payload.Competitions = []Competition{}
	}
	return payload.Competitions, nil
}

// Matches lists one competition's fixtures between two bounds.
//
// The provider treats dateFrom and dateTo as inclusive UTC calendar dates, so
// from and to are converted to their UTC dates and passed through unchanged.
// The whole of the `to` date is therefore included. Bounds are required: this
// client never asks for an unbounded season.
func (c *Client) Matches(ctx context.Context, competition string, from, to time.Time) ([]Match, error) {
	code := strings.ToUpper(strings.TrimSpace(competition))
	if code == "" {
		return nil, errors.New("competition code is required")
	}
	if from.IsZero() || to.IsZero() {
		return nil, errors.New("match date window requires both bounds")
	}

	fromDate := from.UTC().Format(isoDate)
	toDate := to.UTC().Format(isoDate)
	if toDate < fromDate {
		return nil, fmt.Errorf("match date window ends before it starts: %s to %s", fromDate, toDate)
	}

	query := url.Values{}
	query.Set("dateFrom", fromDate)
	query.Set("dateTo", toDate)

	var payload matchesResponse
	path := "/competitions/" + url.PathEscape(code) + "/matches"
	if err := c.do(ctx, path, query, &payload); err != nil {
		return nil, err
	}
	if payload.Matches == nil {
		payload.Matches = []Match{}
	}
	return payload.Matches, nil
}

// do performs one request with the configured timeout and auth header.
func (c *Client) do(ctx context.Context, path string, query url.Values, target any) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	requestURL := c.baseURL + path
	if encoded := query.Encode(); encoded != "" {
		requestURL += "?" + encoded
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("X-Auth-Token", c.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Newsstand/0.1 (match center)")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("get %s: %w", requestURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("read %s: %w", requestURL, err)
	}

	if resp.StatusCode != http.StatusOK {
		return &HTTPError{
			StatusCode: resp.StatusCode,
			URL:        requestURL,
			Body:       truncate(strings.TrimSpace(string(body)), 200),
		}
	}

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("%w: %v", ErrDecode, err)
	}
	return nil
}

// truncate keeps an error body short enough to log.
func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}
