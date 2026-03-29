// Command server is the entrypoint for the hello-service HTTP server.
//
// It wires together configuration, logging, metrics, handlers, and middleware,
// then starts a server with graceful shutdown on SIGINT/SIGTERM.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tonyjoanes/platform/services/hello-service/internal/config"
	"github.com/tonyjoanes/platform/services/hello-service/internal/handlers"
	"github.com/tonyjoanes/platform/services/hello-service/internal/metrics"
	"github.com/tonyjoanes/platform/services/hello-service/internal/middleware"
)

func main() {
	// --- Load configuration from environment variables ---
	cfg := config.Load()

	// --- Structured logger ---
	// log/slog is the standard library structured logger introduced in Go 1.21.
	// JSON format makes logs easy to parse in log aggregation tools (Loki, Splunk, etc.)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("starting hello-service",
		"port", cfg.Port,
		"environment", cfg.Environment,
		"version", cfg.Version,
	)

	// --- Prometheus metrics registry ---
	reg := metrics.NewRegistry()

	// --- HTTP handler ---
	h := handlers.New(logger, reg)

	// Go 1.22 enhanced ServeMux: supports method prefixes (GET, POST, etc.)
	// and path parameters ({name}).
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz",        h.Healthz)
	mux.HandleFunc("GET /readyz",         h.Readyz)
	mux.Handle("GET /metrics",            reg.Handler())
	mux.HandleFunc("GET /hello",          h.Hello)
	mux.HandleFunc("GET /hello/{name}",   h.HelloName)

	// --- Middleware chain ---
	// Order: RequestID → RequestLogger → Recovery → mux
	// RequestID runs first so the ID is available in all subsequent logs.
	handler := middleware.Chain(mux,
		middleware.RequestID(),
		middleware.RequestLogger(logger),
		middleware.Recovery(logger),
	)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
		// Timeouts protect against slow clients and resource exhaustion.
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// --- Graceful shutdown ---
	// Start the server in a goroutine. The main goroutine blocks on the stop
	// channel, waiting for SIGINT (Ctrl-C) or SIGTERM (sent by Kubernetes).
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("http server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server error", "err", err)
			os.Exit(1)
		}
	}()

	<-stop
	logger.Info("shutdown signal received")

	// Give in-flight requests up to 15 seconds to complete before the server exits.
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
		os.Exit(1)
	}

	logger.Info("server stopped cleanly")
}
