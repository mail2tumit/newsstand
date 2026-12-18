package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tumit/newsstand/apps/api/internal/auth"
	"github.com/tumit/newsstand/apps/api/internal/config"
	"github.com/tumit/newsstand/apps/api/internal/db"
	httpapi "github.com/tumit/newsstand/apps/api/internal/http"
	"github.com/tumit/newsstand/apps/api/internal/ratelimit"
	"github.com/tumit/newsstand/apps/api/internal/storage"
	"github.com/tumit/newsstand/apps/api/internal/version"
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

	if pingErr := pool.Ping(ctx); pingErr != nil {
		log.Printf("warning: postgres unreachable at startup (%v); /api/v1/healthz will report degraded", pingErr)
	}

	queries := db.New(pool)

	// Auth and bot defense are server-only: secrets load here, never in the
	// worker, and absent credentials degrade loudly instead of crashing.
	authCfg := config.LoadAuth()
	if err := authCfg.ValidateProduction(); err != nil {
		log.Fatalf("invalid production configuration: %v", err)
	}
	opts := []httpapi.Option{
		httpapi.WithSessionSecret([]byte(authCfg.SessionSecret), authCfg.GoogleClientID),
		httpapi.WithWebOrigin(authCfg.WebOrigin),
		httpapi.WithSecureCookie(authCfg.SecureCookie),
		httpapi.WithRateLimiters(ratelimit.New(10, nil), ratelimit.New(60, nil), ratelimit.New(5, nil)),
		httpapi.WithUploadRateLimiter(ratelimit.New(10, nil)),
	}
	if st := storage.NewFromEnv(); st != nil {
		opts = append(opts, httpapi.WithStorage(st))
		log.Println("image storage configured")
	} else {
		log.Println("warning: image storage not configured (NEON_STORAGE_*); uploads will report unavailable")
	}

	if authCfg.GoogleConfigured() {
		opts = append(opts, httpapi.WithGoogleProvider(&auth.HTTPGoogleProvider{
			ClientID:     authCfg.GoogleClientID,
			ClientSecret: authCfg.GoogleClientSecret,
		}))
	} else {
		log.Println("warning: Google sign-in not configured (GOOGLE_CLIENT_ID/GOOGLE_CLIENT_SECRET/SESSION_SECRET); login will report unavailable")
	}
	router := httpapi.NewRouter(httpapi.NewHandler(queries, opts...))

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("newsstand-api %s listening on :%s", version.Version, cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down newsstand-api...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
