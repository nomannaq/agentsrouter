// The detector scores texts for hidden instructions with Wolf Defender. It runs
// in its own container, because the libraries it needs are written in C.
//
//	POST /score?budget=3s  with the text as the body
//
// It answers with a verdict as JSON. It keeps nothing and never logs a text.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	address = ":8080"
	// maxText is the most our program sends for one result.
	maxText   = 1 << 20
	maxBudget = time.Minute
)

func main() {
	if err := run(); err != nil {
		slog.Error("detector stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	wolf, err := loadWolf("/model")
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr: address, Handler: newHandler(newDetector(wolf)),
		ReadTimeout: 10 * time.Second, WriteTimeout: maxBudget + 10*time.Second, IdleTimeout: 2 * time.Minute,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("detector ready", "address", address)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		ctx, cancel := context.WithTimeout(context.Background(), maxBudget)
		defer cancel()
		return server.Shutdown(ctx)
	}
}

func newHandler(d *detector) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("POST /score", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		budget, err := time.ParseDuration(r.URL.Query().Get("budget"))
		if err != nil || budget <= 0 || budget > maxBudget {
			http.Error(w, "budget must be a duration of at most "+maxBudget.String(), http.StatusBadRequest)
			return
		}
		text, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxText))
		if tooLarge := (*http.MaxBytesError)(nil); errors.As(err, &tooLarge) {
			http.Error(w, "text is too long", http.StatusRequestEntityTooLarge)
			return
		}
		if err != nil {
			http.Error(w, "could not read the text", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithDeadline(r.Context(), start.Add(budget))
		defer cancel()
		result, err := d.score(ctx, string(text))
		if err != nil {
			slog.Error("score", "error", err, "bytes", len(text))
			http.Error(w, "could not score the text", http.StatusInternalServerError)
			return
		}
		slog.Info("scored", "bytes", len(text), "windows", result.Windows, "read", result.Read, "ms", time.Since(start).Milliseconds())
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
	return mux
}
