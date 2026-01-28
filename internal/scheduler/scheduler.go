package scheduler

import (
	"context"
	"log/slog"
	"time"

	"spotify-playlist-downloader/internal/database"
	"spotify-playlist-downloader/internal/models"
	"spotify-playlist-downloader/internal/spotify"
	"spotify-playlist-downloader/internal/worker"
)

type Scheduler struct {
	db       *database.DB
	spotify  *spotify.Client
	pool     *worker.Pool
	interval time.Duration
}

func New(db *database.DB, s *spotify.Client, p *worker.Pool, interval time.Duration) *Scheduler {
	return &Scheduler{
		db:       db,
		spotify:  s,
		pool:     p,
		interval: interval,
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	slog.Info("Scheduler started", "interval", s.interval)

	// Run once immediately
	s.sync(ctx)

	for {
		select {
		case <-ticker.C:
			s.sync(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (s *Scheduler) sync(ctx context.Context) {
	slog.Info("Starting sync cycle")

	playlists, err := s.db.GetActivePlaylists()
	if err != nil {
		slog.Error("Failed to fetch active playlists", "error", err)
		return
	}

	for _, p := range playlists {
		s.syncPlaylist(ctx, p)
	}
}

func (s *Scheduler) syncPlaylist(ctx context.Context, p models.Playlist) {
	// 1. Check for snapshot ID change
	sp, err := s.spotify.GetPlaylist(ctx, p.SpotifyID)
	if err != nil {
		slog.Error("Failed to fetch playlist metadata from Spotify", "spotify_id", p.SpotifyID, "error", err)
		return
	}

	if sp.LastSnapshotID == p.LastSnapshotID {
		slog.Debug("Playlist unchanged, skipping", "name", p.Name)
		return
	}

	slog.Info("Playlist changed, fetching tracks", "name", p.Name)

	// 2. Fetch tracks
	tracks, err := s.spotify.GetPlaylistTracks(ctx, p.SpotifyID)
	if err != nil {
		slog.Error("Failed to fetch tracks from Spotify", "name", p.Name, "error", err)
		return
	}

	// 3. Compare and Enqueue
	newTracksCount := 0
	for _, t := range tracks {
		downloaded, err := s.db.IsTrackDownloaded(p.ID, t.SpotifyID)
		if err != nil {
			slog.Error("Database check failed", "error", err)
			continue
		}

		if !downloaded {
			t.PlaylistID = p.ID
			s.pool.Enqueue(worker.Task{
				Playlist: p,
				Track:    t,
			})
			newTracksCount++
		}
	}

	// 4. Update Snapshot ID in DB
	err = s.db.UpdatePlaylistSnapshot(p.ID, sp.LastSnapshotID)
	if err != nil {
		slog.Error("Failed to update snapshot ID", "name", p.Name, "error", err)
	}

	slog.Info("Sync completed for playlist", "name", p.Name, "new_tracks", newTracksCount)
}
