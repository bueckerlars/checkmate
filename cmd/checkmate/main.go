// Command checkmate connects the core with its adapters and starts the server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"checkmate/internal/adapter/bcrypt"
	"checkmate/internal/adapter/httpapi"
	"checkmate/internal/adapter/sqlite"
	"checkmate/internal/adapter/stockfish"
	"checkmate/internal/adapter/webauthn"
	"checkmate/internal/adapter/webpush"
	"checkmate/internal/app"
	"checkmate/web"
)

// version is set to the release tag at build time.
var version = "dev"

func main() {
	c, err := loadConfig(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	c.http.Version = version
	slog.SetDefault(c.logger(os.Stderr))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, c); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1) //nolint:gocritic // stop has nothing left to do
	}
}

// run serves until ctx ends. Closing the store afterwards moves everything into the database file.
func run(ctx context.Context, c config) (err error) {
	store, err := sqlite.Open(ctx, c.databasePath)
	if err != nil {
		return fmt.Errorf("open database %s: %w", c.databasePath, err)
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	secret, err := store.SessionSecret(ctx)
	if err != nil {
		return err
	}
	pushKey, err := store.PushKey(ctx)
	if err != nil {
		return err
	}
	push, err := webpush.New(pushKey)
	if err != nil {
		return err
	}
	adapters := app.Adapters{
		Store: store, Hasher: bcrypt.Hasher{}, Verifier: webauthn.Verifier{}, Push: push, Ntfy: c.ntfy, Now: time.Now,
	}
	if path, err := exec.LookPath(c.stockfish); err != nil {
		slog.Warn("no games against Stockfish and no analysis, because it was not found", "error", err)
	} else {
		opponent, analyst := stockfish.New(path, 5), stockfish.New(path, 15) // players do not wait for the analysis
		defer opponent.Close()
		defer analyst.Close()
		adapters.Opponent, adapters.Analyst = opponent, analyst
	}
	core, err := app.New(adapters)
	if err != nil {
		return err
	}
	defer core.Stop()
	if err := core.Start(ctx); err != nil {
		return err
	}
	server := &http.Server{
		Addr:              c.listenAddr,
		Handler:           httpapi.New(core, secret, c.http, http.HandlerFunc(web.Serve)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second, // enough for slow phones, but nobody can hold connections forever
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelWarn),
	}
	server.RegisterOnShutdown(core.Stop)
	slog.Info("server starting", "version", version, "address", c.listenAddr, "database", c.databasePath)
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		slog.Info("server stopping")
		timeout, cancel := context.WithTimeout(context.WithoutCancel(ctx), 8*time.Second) // Docker kills after 10
		defer cancel()
		return server.Shutdown(timeout)
	}
}
