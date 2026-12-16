package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	catalogdata "app/catalog"
	"app/internal/api"
	"app/internal/api/gen"
	"app/internal/catalog"
	"app/internal/config"
	"app/internal/store"
)

// serve is the composition root: the only place that knows every package.
func serve(ctx context.Context, cfg config.Config) error {
	tools, err := catalog.Load(catalogdata.Files)
	if err != nil {
		return err
	}
	slog.Info("catalog loaded", "tools", len(tools.Tools()))

	pool, err := store.Open(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Domain services are built here and passed in as fields, e.g.
	// ledger := ledger.New(sqlc.New(pool))
	srv := &api.Server{}

	mux := http.NewServeMux()
	gen.HandlerFromMux(gen.NewStrictHandler(srv, nil), mux)
	// mux.Handle("/v1/p/", relay.Passthrough(...)) when the relay exists

	// ROLE=worker / all: start the River client and lease sweeper here, once they exist.

	httpSrv := &http.Server{Addr: cfg.HTTPAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	serveErr := make(chan error, 1)
	go func() { serveErr <- httpSrv.ListenAndServe() }()
	slog.Info("listening", "addr", cfg.HTTPAddr, "role", cfg.Role)

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	// ListenAndServe returns as soon as Shutdown starts, so wait for Shutdown
	// itself: otherwise the pool closes under requests still in flight.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("serve: shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}
