// Command scrumjam serves the Scrum Jam games.
package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // TZ works on hosts without a zone database

	"github.com/liljimmyk99/Scrum-Jam/internal/config"
	"github.com/liljimmyk99/Scrum-Jam/internal/history"
	"github.com/liljimmyk99/Scrum-Jam/internal/server"
	puzzlefiles "github.com/liljimmyk99/Scrum-Jam/puzzles"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	cfg, err := config.FromEnv(os.Getenv)
	if err != nil {
		log.Error("config", "errType", "invalid")
		os.Exit(1)
	}

	if cfg.AuthorToken != "" {
		// Authoring writes into PUZZLES_DIR, so it must be there at start.
		if info, err := os.Stat(cfg.PuzzlesDir); err != nil || !info.IsDir() {
			log.Error("config", "errType", "puzzles_dir_missing")
			os.Exit(1)
		}
	}
	var puzzleFS fs.FS = puzzlefiles.Files
	if cfg.PuzzlesDir != "" {
		puzzleFS = os.DirFS(cfg.PuzzlesDir)
	}
	opts := []server.Option{server.WithPuzzles(puzzleFS), server.WithLogger(log)}
	if cfg.DataDir != "" {
		// History is off without DATA_DIR; with it, a database that will not
		// open is fatal rather than silently dropping results.
		openCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		store, err := history.Open(openCtx, cfg.DataDir)
		cancel()
		if err != nil {
			log.Error("config", "errType", "history_open_failed")
			os.Exit(1)
		}
		defer store.Close()
		opts = append(opts, server.WithHistory(store))
	}
	srv := server.New(cfg, opts...)
	httpSrv := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, cfg.Port),
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    16 << 10,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdown)
		// Shutdown does not wait for WebSockets; the server closes those.
		if err := srv.Close(shutdown); err != nil {
			log.Warn("shutdown", "errType", "sockets_open")
		}
	}()

	log.Info("listening", "host", cfg.Host, "port", cfg.Port, "tz", cfg.Location.String(), "trustCloudflare", cfg.TrustCloudflare, "authoring", cfg.AuthorToken != "", "history", cfg.DataDir != "")
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("serve", "errType", "listen")
		os.Exit(1)
	}
	<-stopped
}
