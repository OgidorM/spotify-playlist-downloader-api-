package models

import "time"

type Playlist struct {
	ID             int64     `json:"id"`
	SpotifyID      string    `json:"spotify_id"`
	Name           string    `json:"name"`
	URL            string    `json:"url"`
	LastSnapshotID string    `json:"last_snapshot_id"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Track struct {
	ID           int64     `json:"id"`
	PlaylistID   int64     `json:"playlist_id"`
	SpotifyID    string    `json:"spotify_id"`
	Title        string    `json:"title"`
	Artist       string    `json:"artist"`
	FilePath     string    `json:"file_path"`
	DownloadedAt time.Time `json:"downloaded_at"`
}
