// Package matchsync mirrors provider competitions, teams, and matches into
// the store. It mirrors the RSS ingest seam: a Provider interface and a Store
// interface, so tests use fixtures and a recording store with no network,
// token, or database.
//
// PostgresStore is the real Store: it upserts rows by provider ID, resolving
// the internal ids the competition and team foreign keys point at.

package matchsync

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/tumit/newsstand/apps/api/internal/db"
)

// queryer is the slice of the generated queries match sync uses. Depending on
// the interface, rather than *db.Queries, keeps the store testable without a
// database.
type queryer interface {
	UpsertCompetition(ctx context.Context, arg db.UpsertCompetitionParams) (db.Competition, error)
	UpsertTeam(ctx context.Context, arg db.UpsertTeamParams) (db.Team, error)
	GetCompetitionIDByProviderID(ctx context.Context, providerID int64) (int64, error)
	GetTeamIDByProviderID(ctx context.Context, providerID int64) (int64, error)
	UpsertMatch(ctx context.Context, arg db.UpsertMatchParams) (db.Match, error)
}

// PostgresStore adapts generated queries to the Store interface.
type PostgresStore struct {
	queries queryer
}

// NewPostgresStore adapts generated queries to the Store interface.
func NewPostgresStore(queries queryer) *PostgresStore {
	return &PostgresStore{queries: queries}
}

// UpsertCompetition stores a competition, updating it in place when the same
// provider id has been seen before. Rows absent from a provider response are
// left intact rather than deleted.
func (s *PostgresStore) UpsertCompetition(ctx context.Context, competition Competition) error {
	_, err := s.queries.UpsertCompetition(ctx, db.UpsertCompetitionParams{
		ProviderID: competition.ProviderID,
		Code:       competition.Code,
		Name:       competition.Name,
		EmblemUrl:  text(competition.Emblem),
	})
	return err
}

// UpsertTeam stores a team, updating it in place when the same provider id has
// been seen before.
func (s *PostgresStore) UpsertTeam(ctx context.Context, team Team) error {
	_, err := s.queries.UpsertTeam(ctx, db.UpsertTeamParams{
		ProviderID:  team.ProviderID,
		Name:        team.Name,
		ShortName:   text(team.ShortName),
		CrestUrl:    text(team.Crest),
		ClubColours: text(team.ClubColors),
	})
	return err
}

// UpsertMatch stores a match, resolving the competition and both teams from
// their provider ids to internal ids first.
func (s *PostgresStore) UpsertMatch(ctx context.Context, match StoredMatch) error {
	competitionID, err := s.queries.GetCompetitionIDByProviderID(ctx, match.CompetitionProviderID)
	if err != nil {
		return err
	}
	homeTeamID, err := s.queries.GetTeamIDByProviderID(ctx, match.HomeTeamProviderID)
	if err != nil {
		return err
	}
	awayTeamID, err := s.queries.GetTeamIDByProviderID(ctx, match.AwayTeamProviderID)
	if err != nil {
		return err
	}
	_, err = s.queries.UpsertMatch(ctx, db.UpsertMatchParams{
		ProviderID:    match.ProviderID,
		CompetitionID: competitionID,
		HomeTeamID:    homeTeamID,
		AwayTeamID:    awayTeamID,
		KickoffAt:     timestamptz(match.KickoffAt),
		Status:        match.Status,
		HomeScore:     int4(match.HomeScore),
		AwayScore:     int4(match.AwayScore),
	})
	return err
}

// text turns a string into a NULLable text when empty.
func text(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

// timestamptz turns a time into a timestamptz value.
func timestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

// int4 turns a *int into a NULLable int4.
func int4(value *int) pgtype.Int4 {
	if value == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*value), Valid: true}
}
