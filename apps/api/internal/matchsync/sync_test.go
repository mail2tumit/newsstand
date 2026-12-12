package matchsync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tumit/newsstand/apps/api/internal/footballdata"
)

// fakeProvider serves fixture-decoded data or an error, without network.
type fakeProvider struct {
	competitions     []footballdata.Competition
	compErr          error
	matchesByCode    map[string][]footballdata.Match
	matchErrs        map[string]error
	competitionsHits int
	matchesHits      []string
	blockOnMatches   bool
}

func (p *fakeProvider) Competitions(_ context.Context) ([]footballdata.Competition, error) {
	p.competitionsHits++
	if p.compErr != nil {
		return nil, p.compErr
	}
	return p.competitions, nil
}

func (p *fakeProvider) Matches(ctx context.Context, code string, _, _ time.Time) ([]footballdata.Match, error) {
	p.matchesHits = append(p.matchesHits, code)
	if p.blockOnMatches {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if err, ok := p.matchErrs[code]; ok {
		return nil, err
	}
	return p.matchesByCode[code], nil
}

// recordingStore remembers upserts keyed by provider ID, mirroring Postgres
// ON CONFLICT upserts. It never deletes.
type recordingStore struct {
	competitions map[int64]Competition
	teams        map[int64]Team
	matches      map[int64]StoredMatch
	calls        []string
}

func newRecordingStore() *recordingStore {
	return &recordingStore{
		competitions: map[int64]Competition{},
		teams:        map[int64]Team{},
		matches:      map[int64]StoredMatch{},
	}
}

func (s *recordingStore) UpsertCompetition(_ context.Context, c Competition) error {
	s.calls = append(s.calls, "competition")
	s.competitions[c.ProviderID] = c
	return nil
}

func (s *recordingStore) UpsertTeam(_ context.Context, t Team) error {
	s.calls = append(s.calls, "team")
	s.teams[t.ProviderID] = t
	return nil
}

func (s *recordingStore) UpsertMatch(_ context.Context, m StoredMatch) error {
	s.calls = append(s.calls, "match")
	s.matches[m.ProviderID] = m
	return nil
}

func fixtureCompetitions(t *testing.T) []footballdata.Competition {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "footballdata", "testdata", "competitions.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var payload struct {
		Competitions []footballdata.Competition `json:"competitions"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return payload.Competitions
}

func fixtureMatches(t *testing.T) []footballdata.Match {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "footballdata", "testdata", "matches.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var payload struct {
		Matches []footballdata.Match `json:"matches"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return payload.Matches
}

func newTestSyncer(p Provider, s Store, codes []string, logger *log.Logger) *Syncer {
	return New(p, s, Options{
		CompetitionCodes: codes,
		FromDays:         -3,
		ToDays:           14,
		Logger:           logger,
		Now:              func() time.Time { return time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC) },
	})
}

func TestRunUpsertsCompetitionsTeamsMatchesWithinBudget(t *testing.T) {
	provider := &fakeProvider{
		competitions:  fixtureCompetitions(t),
		matchesByCode: map[string][]footballdata.Match{"PL": fixtureMatches(t), "CL": fixtureMatches(t)},
	}
	store := newRecordingStore()
	syncer := newTestSyncer(provider, store, []string{"PL", "CL"}, log.New(bytes.NewBuffer(nil), "", 0))

	report, err := syncer.Run(context.Background())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.Total() != 2 || report.Failed() != 0 {
		t.Errorf("report total/failed = %d/%d, want 2/0", report.Total(), report.Failed())
	}
	// Budget: exactly 1 competitions request, 1 matches request per competition.
	if provider.competitionsHits != 1 {
		t.Errorf("competitions requests = %d, want 1", provider.competitionsHits)
	}
	if len(provider.matchesHits) != 2 {
		t.Errorf("matches requests = %v, want one per competition (2)", provider.matchesHits)
	}
	if len(store.competitions) != 2 {
		t.Errorf("competitions upserted = %d, want 2", len(store.competitions))
	}
	if store.competitions[2021].Code != "PL" {
		t.Errorf("competition 2021 = %+v, want PL", store.competitions[2021])
	}
	if len(store.teams) != 4 {
		t.Errorf("teams upserted = %d, want 4 unique teams", len(store.teams))
	}
	if len(store.matches) != 2 {
		t.Fatalf("matches upserted = %d, want 2", len(store.matches))
	}
	finished := store.matches[560690]
	if finished.Status != "finished" {
		t.Errorf("FINISHED mapped to %q, want finished", finished.Status)
	}
	if finished.HomeScore == nil || *finished.HomeScore != 2 || finished.AwayScore == nil || *finished.AwayScore != 1 {
		t.Errorf("scores = %v/%v, want 2/1", finished.HomeScore, finished.AwayScore)
	}
	timed := store.matches[560689]
	if timed.Status != "scheduled" {
		t.Errorf("TIMED (not named by enum) mapped to %q, want scheduled", timed.Status)
	}
	if timed.HomeScore != nil {
		t.Errorf("TIMED match score = %v, want nil", *timed.HomeScore)
	}
	// Order: competitions before any match upsert.
	if len(store.calls) == 0 || store.calls[0] != "competition" {
		t.Errorf("first upsert = %v, want competition first", store.calls)
	}
}

func TestRunRepeatedUpdatesInPlaceAndLeavesAbsentRows(t *testing.T) {
	provider := &fakeProvider{
		competitions:  fixtureCompetitions(t),
		matchesByCode: map[string][]footballdata.Match{"PL": fixtureMatches(t)},
	}
	store := newRecordingStore()
	store.matches[999999] = StoredMatch{ProviderID: 999999, Status: "scheduled"}
	syncer := newTestSyncer(provider, store, []string{"PL"}, log.New(bytes.NewBuffer(nil), "", 0))

	if _, err := syncer.Run(context.Background()); err != nil {
		t.Fatalf("first Run: %v", err)
	}
	// Second run with a changed status still updates the same provider row.
	second := fixtureMatches(t)
	second[0].Status = "SCHEDULED"
	second[0].Score.FullTime.Home = nil
	second[0].Score.FullTime.Away = nil
	provider.matchesByCode["PL"] = second
	if _, err := syncer.Run(context.Background()); err != nil {
		t.Fatalf("second Run: %v", err)
	}
	if len(store.matches) != 3 { // 2 synced + 1 pre-existing absent row
		t.Errorf("distinct matches = %d, want 3 (in-place update, absent row kept)", len(store.matches))
	}
	if got := store.matches[560690].Status; got != "scheduled" {
		t.Errorf("updated status = %q, want scheduled", got)
	}
	if _, ok := store.matches[999999]; !ok {
		t.Error("row absent from provider response was deleted")
	}
}

func TestRunFailingCompetitionIsLoggedAndSkipped(t *testing.T) {
	var buf bytes.Buffer
	provider := &fakeProvider{
		competitions:  fixtureCompetitions(t),
		matchesByCode: map[string][]footballdata.Match{"PL": fixtureMatches(t)},
		matchErrs:     map[string]error{"CL": errors.New("upstream boom")},
	}
	store := newRecordingStore()
	syncer := newTestSyncer(provider, store, []string{"PL", "CL"}, log.New(&buf, "", 0))

	report, err := syncer.Run(context.Background())
	if err != nil {
		t.Fatalf("Run: %v, want partial success", err)
	}
	if report.Failed() != 1 || report.Total() != 2 {
		t.Errorf("failed/total = %d/%d, want 1/2", report.Failed(), report.Total())
	}
	if len(store.matches) != 2 {
		t.Errorf("matches from healthy PL = %d, want 2", len(store.matches))
	}
	if !strings.Contains(buf.String(), "CL") {
		t.Errorf("per-competition failure not logged with code; log=%q", buf.String())
	}
}

func TestRunAllFailingIsFailedRun(t *testing.T) {
	provider := &fakeProvider{compErr: errors.New("down")}
	syncer := newTestSyncer(provider, newRecordingStore(), []string{"PL"}, log.New(bytes.NewBuffer(nil), "", 0))
	if _, err := syncer.Run(context.Background()); !errors.Is(err, ErrAllFailed) {
		t.Fatalf("err = %v, want ErrAllFailed", err)
	}

	provider2 := &fakeProvider{
		competitions: fixtureCompetitions(t),
		matchErrs:    map[string]error{"PL": errors.New("down"), "CL": errors.New("down")},
	}
	syncer2 := newTestSyncer(provider2, newRecordingStore(), []string{"PL", "CL"}, log.New(bytes.NewBuffer(nil), "", 0))
	if _, err := syncer2.Run(context.Background()); !errors.Is(err, ErrAllFailed) {
		t.Fatalf("err = %v, want ErrAllFailed", err)
	}
}

func TestRunCancellationReturnsPromptly(t *testing.T) {
	provider := &fakeProvider{competitions: fixtureCompetitions(t), blockOnMatches: true}
	syncer := newTestSyncer(provider, newRecordingStore(), []string{"PL"}, log.New(bytes.NewBuffer(nil), "", 0))
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	done := make(chan error, 1)
	go func() {
		_, err := syncer.Run(ctx)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("Run returned nil after cancellation")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return promptly on cancellation")
	}
}

func TestMapStatus(t *testing.T) {
	cases := map[string]string{
		"SCHEDULED": "scheduled", "TIMED": "scheduled",
		"IN_PLAY": "live", "PAUSED": "live",
		"FINISHED": "finished", "AWARDED": "finished",
		"SUSPENDED": "postponed", "POSTPONED": "postponed",
		"CANCELLED":     "cancelled",
		"SOMETHING_NEW": "scheduled", // unknown falls back to a valid enum value
		"":              "scheduled",
	}
	for in, want := range cases {
		if got := MapStatus(in); got != want {
			t.Errorf("MapStatus(%q) = %q, want %q", in, got, want)
		}
	}
}
