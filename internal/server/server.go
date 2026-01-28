package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"spotify-playlist-downloader/internal/database"
	"spotify-playlist-downloader/internal/models"
	"spotify-playlist-downloader/internal/spotify"
)

type Server struct {
	db      *database.DB
	spotify *spotify.Client
}

func New(db *database.DB, s *spotify.Client) *Server {
	return &Server{db: db, spotify: s}
}

func (s *Server) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/playlists", s.handlePlaylists)
	return mux
}

func (s *Server) handlePlaylists(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		playlists, err := s.db.GetActivePlaylists()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(playlists)

	case http.MethodPost:
		var req struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Extract ID from URL: https://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM3M?si=...
		parts := strings.Split(req.URL, "/playlist/")
		if len(parts) < 2 {
			http.Error(w, "invalid spotify playlist url", http.StatusBadRequest)
			return
		}
		playlistID := strings.Split(parts[1], "?")[0]

		// Fetch initial metadata
		p, err := s.spotify.GetPlaylist(r.Context(), playlistID)
		if err != nil {
			http.Error(w, "failed to fetch playlist from spotify: "+err.Error(), http.StatusBadRequest)
			return
		}
		p.URL = req.URL

		if err := s.db.AddPlaylist(*p); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(p)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
