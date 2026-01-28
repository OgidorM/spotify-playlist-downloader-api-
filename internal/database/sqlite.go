package database

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
}

func New(storagePath string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(storagePath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	db, err := sql.Open("sqlite", storagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	slog.Info("Connected to SQLite database", "path", storagePath)

	if err := applyMigrations(db); err != nil {
		return nil, err
	}

	return &DB{db}, nil
}

func applyMigrations(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS playlists (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		spotify_id TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		url TEXT NOT NULL,
		last_snapshot_id TEXT DEFAULT '',
		is_active BOOLEAN DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS tracks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		playlist_id INTEGER NOT NULL,
		spotify_id TEXT NOT NULL,
		title TEXT,
		artist TEXT,
		file_path TEXT,
		downloaded_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(playlist_id) REFERENCES playlists(id) ON DELETE CASCADE,
		UNIQUE(playlist_id, spotify_id)
	);
	`

	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	slog.Info("Database schema applied successfully")
	return nil
}

func (db *DB) GetActivePlaylists() ([]models.Playlist, error) {
	rows, err := db.Query("SELECT id, spotify_id, name, url, last_snapshot_id FROM playlists WHERE is_active = 1")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var playlists []models.Playlist
	for rows.Next() {
		var p models.Playlist
		if err := rows.Scan(&p.ID, &p.SpotifyID, &p.Name, &p.URL, &p.LastSnapshotID); err != nil {
			return nil, err
		}
		playlists = append(playlists, p)
	}
	return playlists, nil
}

func (db *DB) UpdatePlaylistSnapshot(id int64, snapshotID string) error {
	_, err := db.Exec("UPDATE playlists SET last_snapshot_id = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", snapshotID, id)
	return err
}

func (db *DB) IsTrackDownloaded(playlistID int64, spotifyTrackID string) (bool, error) {
	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM tracks WHERE playlist_id = ? AND spotify_id = ?)", playlistID, spotifyTrackID).Scan(&exists)
	return exists, err
}

func (db *DB) SaveTrack(track models.Track) error {
	_, err := db.Exec(`
		INSERT INTO tracks (playlist_id, spotify_id, title, artist, file_path)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(playlist_id, spotify_id) DO UPDATE SET
			title = excluded.title,
			artist = excluded.artist,
			file_path = excluded.file_path,
			downloaded_at = CURRENT_TIMESTAMP
	`, track.PlaylistID, track.SpotifyID, track.Title, track.Artist, track.FilePath)
	return err
}

func (db *DB) AddPlaylist(p models.Playlist) error {
	_, err := db.Exec(`
		INSERT INTO playlists (spotify_id, name, url, last_snapshot_id)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(spotify_id) DO UPDATE SET
			name = excluded.name,
			url = excluded.url
	`, p.SpotifyID, p.Name, p.URL, p.LastSnapshotID)
	return err
}
