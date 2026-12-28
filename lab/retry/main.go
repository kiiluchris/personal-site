// Command retry serves the retry playground's backend.
package main

import (
	"context"
	crand "crypto/rand"
	"errors"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"retrylab/internal/api"
	"retrylab/internal/core"
	"retrylab/internal/platform"
	"retrylab/internal/ratelimit"
)

type realDice struct{}

func (realDice) Float64() float64 { return rand.Float64() }

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

// realIDs are unguessable: a session's ID is all a visitor needs to use it.
type realIDs struct{}

func (realIDs) NewID() string { return crand.Text() }

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	port := env("PORT", "8080")
	origins := strings.Split(env("ALLOWED_ORIGINS", "https://kiilu.dev,http://localhost:4321"), ",")

	svc := core.NewService(core.Config{SessionTTL: time.Hour, MaxSessions: 10_000}, realDice{}, realClock{}, realIDs{})

	mux := http.NewServeMux()
	api.New(svc, logger).Routes(mux)

	// A Pay click can mean up to 5 requests (4 attempts + a summary), so allow
	// 4 req/s sustained and bursts of 60 per visitor. Humans won't notice; scripts will.
	limiter := ratelimit.New(240, 60)
	var handler http.Handler = mux
	handler = platform.LimitBody(4<<10, handler)
	handler = platform.RateLimit(limiter.Allow, handler)
	handler = platform.CORS(origins, handler)
	handler = platform.Log(logger, handler)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Expired sessions are swept every minute.
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if n := svc.Sweep(ctx); n > 0 {
					logger.Info("swept sessions", "removed", n)
				}
			}
		}
	}()

	// Idle clients are forgotten so the limiter can't grow forever.
	go func() {
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-t.C:
				limiter.Forget(now.Add(-10 * time.Minute))
			}
		}
	}()

	go func() {
		logger.Info("lab awake", "port", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	logger.Info("lab going to sleep")
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
