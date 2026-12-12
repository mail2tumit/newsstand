// Package matchsync mirrors provider competitions, teams, and matches into
// the store. It mirrors the RSS ingest seam: a Provider interface and a Store
// interface, so tests use fixtures and a recording store with no network,
// token, or database.
package matchsync

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"github.com/tumit/newsstand/apps/api/internal/footballdata"
)

// MaxCompetitionCodes caps configured competitions so one startup burst
// (1 competitions request + 1 matches request per competition) stays under
// the provider free tier's 10-requests-per-minute limit.
const MaxCompetitionCodes = 8

// DefaultFromDays / DefaultToDays bound the sync window when unset.
const (
	DefaultFromDays = -3
	DefaultToDays   = 14
)

// Competition is the stored representation of a provider competition.
type Competition struct {
	ProviderID int64
	Code       string
	Name       string
	Emblem     string
}

// Team is the stored representation of a provider team.
type Team struct {
	ProviderID int64
	Name       string
	ShortName  string
	Crest      string
	ClubColors string
}

// StoredMatch is the stored representation of a provider match. Teams and
// the competition are referenced by provider ID; the Postgres store resolves
// them to internal IDs.
type StoredMatch struct {
	ProviderID            int64
	CompetitionProviderID int64
	HomeTeamProviderID    int64
	AwayTeamProviderID    int64
	KickoffAt             time.Time
	Status                string
	HomeScore             *int
	AwayScore             *int
}

// Provider is the slice of the football-data client the sync needs.
type Provider interface {
	Competitions(ctx context.Context) ([]footballdata.Competition, error)
	Matches(ctx context.Context, competition string, from, to time.Time) ([]footballdata.Match, error)
}

// Store upserts rows by provider ID and never deletes absent rows.
type Store interface {
	UpsertCompetition(ctx context.Context, competition Competition) error
	UpsertTeam(ctx context.Context, team Team) error
	UpsertMatch(ctx context.Context, match StoredMatch) error
}

// CompStats is the outcome for one competition in a run.
type CompStats struct {
	Competition string
	Seen        int
	Stored      int
	Err         error
}

// Report is the outcome of a whole run.
type Report struct {
	Competitions []CompStats
}

// Total is how many competitions were attempted.
func (r Report) Total() int { return len(r.Competitions) }

// Failed is how many competitions failed.
func (r Report) Failed() int {
	failed := 0
	for _, c := range r.Competitions {
		if c.Err != nil {
			failed++
		}
	}
	return failed
}

// Stored is how many matches were upserted across all competitions.
func (r Report) Stored() int {
	stored := 0
	for _, c := range r.Competitions {
		stored += c.Stored
	}
	return stored
}

// ErrAllFailed is returned when a run attempted at least one competition (or
// the competitions fetch itself) and everything failed.
var ErrAllFailed = errors.New("every match sync request failed")

// Options configures a Syncer.
type Options struct {
	CompetitionCodes []string
	FromDays         int
	ToDays           int
	Logger           *log.Logger
	Now              func() time.Time
}

// Syncer upserts provider data into the store.
type Syncer struct {
	provider Provider
	store    Store
	codes    []string
	fromDays int
	toDays   int
	logger   *log.Logger
	now      func() time.Time
}

// New builds a Syncer. Codes are normalised (upper-case, de-duplicated) and
// capped at MaxCompetitionCodes.
func New(provider Provider, store Store, opts Options) *Syncer {
	logger := opts.Logger
	if logger == nil {
		logger = log.New(io.Discard, "", 0)
	}
	now := opts.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	fromDays, toDays := opts.FromDays, opts.ToDays
	if fromDays == 0 && toDays == 0 {
		fromDays, toDays = DefaultFromDays, DefaultToDays
	}
	if toDays < fromDays {
		toDays = fromDays
	}
	codes := NormaliseCodes(opts.CompetitionCodes)
	if len(codes) > MaxCompetitionCodes {
		logger.Printf("match sync: %d competition codes configured, exceeds cap %d; using first %d", len(opts.CompetitionCodes), MaxCompetitionCodes, MaxCompetitionCodes)
		codes = codes[:MaxCompetitionCodes]
	}
	return &Syncer{provider: provider, store: store, codes: codes, fromDays: fromDays, toDays: toDays, logger: logger, now: now}
}

// NormaliseCodes upper-cases, trims, drops empties, and de-duplicates.
func NormaliseCodes(codes []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, c := range codes {
		c = strings.ToUpper(strings.TrimSpace(c))
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

// MapStatus maps a provider status onto the stored five-value enum.
// Unknown statuses fall back to scheduled rather than violating the
// matches_status_check constraint.
func MapStatus(providerStatus string) string {
	switch strings.ToUpper(strings.TrimSpace(providerStatus)) {
	case "SCHEDULED", "TIMED":
		return "scheduled"
	case "IN_PLAY", "PAUSED":
		return "live"
	case "FINISHED", "AWARDED":
		return "finished"
	case "SUSPENDED", "POSTPONED":
		return "postponed"
	case "CANCELLED":
		return "cancelled"
	default:
		return "scheduled"
	}
}

// Run performs one sync: one competitions request, upserts for the
// configured competitions, then one matches request per configured
// competition. A failing competition is logged and skipped; a total failure
// is returned as ErrAllFailed.
func (s *Syncer) Run(ctx context.Context) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	now := s.now().UTC()
	from := now.AddDate(0, 0, s.fromDays)
	to := now.AddDate(0, 0, s.toDays)

	competitions, err := s.provider.Competitions(ctx)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Report{}, ctxErr
		}
		return Report{}, fmt.Errorf("%w: competitions: %v", ErrAllFailed, err)
	}

	byCode := map[string]footballdata.Competition{}
	for _, c := range competitions {
		byCode[strings.ToUpper(strings.TrimSpace(c.Code))] = c
	}

	// Competitions first, in configured order, for codes the provider lists.
	competitionProviderID := map[string]int64{}
	for _, code := range s.codes {
		c, ok := byCode[code]
		if !ok {
			continue
		}
		competitionProviderID[code] = c.ID
		if err := s.store.UpsertCompetition(ctx, Competition{
			ProviderID: c.ID, Code: strings.ToUpper(strings.TrimSpace(c.Code)), Name: c.Name, Emblem: c.Emblem,
		}); err != nil {
			s.logger.Printf("match sync: upsert competition %s failed: %v", code, err)
		}
	}

	report := Report{Competitions: make([]CompStats, 0, len(s.codes))}
	seenTeams := map[int64]bool{}

	for _, code := range s.codes {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		stats := CompStats{Competition: code}
		matches, err := s.provider.Matches(ctx, code, from, to)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return report, ctxErr
			}
			stats.Err = err
			s.logger.Printf("match sync: competition %s failed: %v", code, err)
			report.Competitions = append(report.Competitions, stats)
			continue
		}

		compID := competitionProviderID[code]
		for _, m := range matches {
			stats.Seen++
			if m.HomeTeam.ID == 0 || m.AwayTeam.ID == 0 || m.HomeTeam.ID == m.AwayTeam.ID {
				continue
			}
			for _, t := range []footballdata.Team{m.HomeTeam, m.AwayTeam} {
				if seenTeams[t.ID] {
					continue
				}
				seenTeams[t.ID] = true
				if err := s.store.UpsertTeam(ctx, Team{
					ProviderID: t.ID, Name: t.Name, ShortName: t.ShortName, Crest: t.Crest, ClubColors: t.ClubColors,
				}); err != nil {
					stats.Err = err
					s.logger.Printf("match sync: upsert team %d for competition %s failed: %v", t.ID, code, err)
				}
			}
			if stats.Err != nil {
				continue
			}
			stored := StoredMatch{
				ProviderID:            m.ID,
				CompetitionProviderID: compID,
				HomeTeamProviderID:    m.HomeTeam.ID,
				AwayTeamProviderID:    m.AwayTeam.ID,
				KickoffAt:             m.UTCDate,
				Status:                MapStatus(m.Status),
				HomeScore:             copyScore(m.Score.FullTime.Home),
				AwayScore:             copyScore(m.Score.FullTime.Away),
			}
			// A half-present score would violate the shape check; treat as none.
			if (stored.HomeScore == nil) != (stored.AwayScore == nil) {
				stored.HomeScore, stored.AwayScore = nil, nil
			}
			if err := s.store.UpsertMatch(ctx, stored); err != nil {
				stats.Err = err
				s.logger.Printf("match sync: upsert match %d for competition %s failed: %v", m.ID, code, err)
				continue
			}
			stats.Stored++
		}
		report.Competitions = append(report.Competitions, stats)
	}

	if report.Total() > 0 && report.Failed() == report.Total() {
		return report, ErrAllFailed
	}
	return report, nil
}

func copyScore(v *int) *int {
	if v == nil {
		return nil
	}
	out := *v
	return &out
}
