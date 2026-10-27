package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"usd-to-bs-converter/internal/rates"
)

// version is overwritten at build time with -ldflags "-X main.version=...".
var version = "dev"

type config struct {
	port            string
	staticDir       string
	allowedOrigin   string
	dolarAPIBaseURL string
	ratesTTL        time.Duration
	logLevel        slog.Level
}

func loadConfig() config {
	cfg := config{
		port:            envOrDefault("PORT", "8080"),
		staticDir:       envOrDefault("STATIC_DIR", "public"),
		allowedOrigin:   strings.TrimRight(os.Getenv("ALLOWED_ORIGIN"), "/"),
		dolarAPIBaseURL: envOrDefault("DOLARAPI_BASE_URL", "https://ve.dolarapi.com/v1"),
		ratesTTL:        5 * time.Minute,
		logLevel:        slog.LevelInfo,
	}
	if raw := os.Getenv("RATES_TTL"); raw != "" {
		if ttl, err := time.ParseDuration(raw); err == nil && ttl > 0 {
			cfg.ratesTTL = ttl
		} else {
			slog.Warn("invalid RATES_TTL, using default", "value", raw)
		}
	}
	switch strings.ToLower(os.Getenv("LOG_LEVEL")) {
	case "debug":
		cfg.logLevel = slog.LevelDebug
	case "warn":
		cfg.logLevel = slog.LevelWarn
	case "error":
		cfg.logLevel = slog.LevelError
	}
	return cfg
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func main() {
	cfg := loadConfig()
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.logLevel})))

	client := &http.Client{Timeout: 8 * time.Second}
	provider := &rates.DolarAPI{BaseURL: cfg.dolarAPIBaseURL, Client: client}
	service := rates.NewService(rates.ProviderConfig{Provider: provider, TTL: cfg.ratesTTL})

	api := &API{rates: service, staticDir: cfg.staticDir, version: version}

	server := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           newHandler(api, cfg.allowedOrigin),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", server.Addr, "static_dir", cfg.staticDir, "version", version)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		slog.Error("server failed", "error", err)
		os.Exit(1)
	case <-ctx.Done():
		slog.Info("shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	slog.Info("bye")
}
