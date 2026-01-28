package downloader

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"path/filepath"

	"spotify-playlist-downloader/internal/models"
)

type Downloader struct {
	downloadRoot string
}

func New(downloadRoot string) *Downloader {
	return &Downloader{
		downloadRoot: downloadRoot,
	}
}

func (d *Downloader) Download(ctx context.Context, playlist models.Playlist, track models.Track) (string, error) {
	// Destination: downloadRoot/PlaylistName/Artist - Title.mp3
	playlistDir := filepath.Join(d.downloadRoot, playlist.Name)
	fileName := fmt.Sprintf("%s - %s.mp3", track.Artist, track.Title)
	filePath := filepath.Join(playlistDir, fileName)

	slog.Info("Downloading track", "track", track.Title, "artist", track.Artist, "playlist", playlist.Name)

	// yt-dlp command
	// We search for the track on YouTube using "ytsearch:"
	searchQuery := fmt.Sprintf("ytsearch:%s - %s", track.Artist, track.Title)

	args := []string{
		"--extract-audio",
		"--audio-format", "mp3",
		"--audio-quality", "0",
		"--add-metadata",
		"--embed-thumbnail",
		"--output", filePath,
		searchQuery,
	}

	cmd := exec.CommandContext(ctx, "yt-dlp", args...)

	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("yt-dlp failed: %w, output: %s", err, string(output))
	}

	return filePath, nil
}
