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
	"github.com/tumit/newsstand/apps/api/internal/ingest"
)

func main() {
	cfg := config.Load()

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

	// The polling loop runs on its own so shutdown can be bounded: cancellation
	// asks the loop to stop, and main waits only so long for it to unwind rather
	// than hanging on a wedged fetch or query.
	done := make(chan struct{})
	go func() {
		defer close(done)
		poll(ctx, syncer, cfg.PollInterval)
	}()

	<-ctx.Done()
	log.Println("shutting down newsstand-worker...")

	select {
	case <-done:
		log.Println("newsstand-worker stopped")
	case <-time.After(shutdownTimeout):
		log.Printf("newsstand-worker did not stop within %s; exiting", shutdownTimeout)
	}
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
