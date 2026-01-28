package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"spotify-playlist-downloader/internal/config"
	"spotify-playlist-downloader/internal/database"
	"spotify-playlist-downloader/internal/downloader"
	"spotify-playlist-downloader/internal/scheduler"
	"spotify-playlist-downloader/internal/server"
	"spotify-playlist-downloader/internal/spotify"
	"spotify-playlist-downloader/internal/worker"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()

	// 1. Database
	db, err := database.New(cfg.DatabasePath)
	if err != nil {
		slog.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}

	// 2. Spotify Client
	spotifyClient := spotify.NewClient(cfg.SpotifyClientID, cfg.SpotifyClientSecret)

	// 3. Downloader
	dl := downloader.New(cfg.DownloadRoot)

	// 4. Worker Pool
	pool := worker.NewPool(db, dl, cfg.WorkerCount)

	// 5. Scheduler
	sch := scheduler.New(db, spotifyClient, pool, cfg.PollingInterval)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go sch.Start(ctx)

	// 6. HTTP Server
	srv := server.New(db, spotifyClient)
	httpServer := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: srv.Routes(),
	}

	go func() {
		slog.Info("Server listening", "port", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP server failed", "error", err)
		}
	}()

	// Graceful Shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop
	slog.Info("Shutting down...")

	cancel() // Stop scheduler
	pool.Shutdown()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	httpServer.Shutdown(shutdownCtx)

	slog.Info("SpotSync-Go stopped gracefully")
}
