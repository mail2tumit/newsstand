// Command worker polls the configured outlet feeds and stores their articles.
// It is deliberately separate from the API server: the API stays request-only,
// and each process can shut down on its own terms.
package main

import (
	"context"
	"errors"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tumit/newsstand/apps/api/internal/config"
	"github.com/tumit/newsstand/apps/api/internal/db"
	"github.com/tumit/newsstand/apps/api/internal/footballdata"
	"github.com/tumit/newsstand/apps/api/internal/ingest"
	"github.com/tumit/newsstand/apps/api/internal/matchsync"
)

func main() {
	cfg := config.Load()
	matchCfg := config.LoadMatchSyncConfig()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("create postgres pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("postgres unreachable: %v", err)
	}

	syncer := ingest.New(ingest.NewHTTPFetcher(), ingest.NewPostgresStore(db.New(pool)))

	// Match sync job: worker-only token, its own interval and its own context.
	// A missing token disables the job with a clear log line rather than
	// crashing the worker; RSS ingestion keeps running.
	var matchSyncer *matchsync.Syncer
	if matchCfg.Token == "" {
		log.Println("match sync disabled: FOOTBALL_DATA_API_TOKEN not set; RSS ingestion continues without match data")
	} else {
		matchSyncer = matchsync.New(footballdata.New(footballdata.Config{
			Token:   matchCfg.Token,
			Timeout: footballdata.DefaultTimeout,
		}, nil),
			matchsync.NewPostgresStore(db.New(pool)),
			matchsync.Options{
				CompetitionCodes: matchCfg.CompetitionCodes,
				FromDays:         matchCfg.FromDays,
				ToDays:           matchCfg.ToDays,
				Logger:           log.New(log.Default().Writer(), "[matchsync] ", log.LstdFlags),
			})
	}

	// Each job runs on its own polling loop so one job's failure does not
	// stop the other, and shutdown stays bounded across both.
	doneRSS := make(chan struct{})
	doneMatch := make(chan struct{})

	go func() {
		defer close(doneRSS)
		poll(ctx, syncer, cfg.PollInterval)
	}()
	go func() {
		defer close(doneMatch)
		if matchSyncer == nil {
			return
		}
		pollMatches(ctx, matchSyncer, matchCfg.Interval)
	}()

	<-ctx.Done()
	log.Println("shutting down newsstand-worker...")

	select {
	case <-doneRSS:
	case <-time.After(shutdownTimeout):
		log.Printf("newsstand-worker RSS job did not stop within %s; exiting", shutdownTimeout)
	}
	select {
	case <-doneMatch:
	case <-time.After(shutdownTimeout):
		log.Printf("newsstand-worker match sync job did not stop within %s; exiting", shutdownTimeout)
	}
	log.Println("newsstand-worker stopped")
}

// shutdownTimeout bounds how long main waits for an interrupted sync to unwind.
const shutdownTimeout = 5 * time.Second

// poll performs one sync at startup so a fresh start does not wait for the
// first tick, then syncs on a fixed interval until ctx is cancelled.
func poll(ctx context.Context, syncer *ingest.Syncer, interval time.Duration) {
	runOnce(ctx, syncer)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("newsstand-worker polling every %s", interval)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runOnce(ctx, syncer)
		}
	}
}

// pollMatches performs one match sync at startup so a fresh start does not
// wait for the first tick, then syncs on its own interval until ctx is
// cancelled. Its own interval/context means one job's failure does not stop
// the other.
func pollMatches(ctx context.Context, syncer *matchsync.Syncer, interval time.Duration) {
	runMatches(ctx, syncer)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("match sync polling every %s", interval)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runMatches(ctx, syncer)
		}
	}
}

// runOnce performs one ingestion run and reports it. Per-outlet failures are
// logged here; a run where every outlet failed is reported as a failed run.
func runOnce(ctx context.Context, syncer *ingest.Syncer) {
	report, err := syncer.SyncAll(ctx)

	for _, stats := range report.Sources {
		if stats.Err != nil {
			log.Printf("source %s failed after %d items: %v", stats.Source, stats.Stored, stats.Err)
			continue
		}
		log.Printf("source %s: %d items seen, %d stored or updated", stats.Source, stats.Seen, stats.Stored)
	}

	switch {
	case err != nil && ctx.Err() == nil:
		log.Printf("run failed: %d of %d sources failed, %d articles stored: %v",
			report.Failed(), report.Total(), report.Stored(), err)
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		log.Printf("run interrupted during shutdown")
	case report.Failed() > 0:
		log.Printf("run finished with failures: %d of %d sources failed, %d articles stored or updated",
			report.Failed(), report.Total(), report.Stored())
	default:
		log.Printf("run complete: %d sources, %d articles stored or updated", report.Total(), report.Stored())
	}
}

// runMatches performs one match sync run and reports it. A per-competition
// failure is logged and skipped; a total failure is reported without
// panicking so the RSS job can keep running.
func runMatches(ctx context.Context, syncer *matchsync.Syncer) {
	report, err := syncer.Run(ctx)

	for _, stats := range report.Competitions {
		if stats.Err != nil {
			log.Printf("match sync competition %s failed after %d stored: %v", stats.Competition, stats.Stored, stats.Err)
			continue
		}
		log.Printf("match sync competition %s: %d matches seen, %d stored or updated",
			stats.Competition, stats.Seen, stats.Stored)
	}

	switch {
	case err != nil && ctx.Err() == nil:
		log.Printf("match sync run failed: %d of %d competitions failed, %d matches stored: %v",
			report.Failed(), report.Total(), report.Stored(), err)
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		log.Printf("match sync run interrupted during shutdown")
	case report.Failed() > 0:
		log.Printf("match sync run finished with failures: %d of %d competitions failed, %d matches stored or updated",
			report.Failed(), report.Total(), report.Stored())
	default:
		log.Printf("match sync run complete: %d competitions, %d matches stored or updated", report.Total(), report.Stored())
	}
}
