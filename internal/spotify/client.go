package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"spotify-playlist-downloader/internal/models"
)

type Client struct {
	clientID     string
	clientSecret string
	token        string
	tokenExpiry  time.Time
	httpClient   *http.Client
}

type authResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

func NewClient(clientID, clientSecret string) *Client {
	return &Client{
		clientID:     clientID,
		clientSecret: clientSecret,
		httpClient:   &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) authenticate(ctx context.Context) error {
	if time.Now().Before(c.tokenExpiry) && c.token != "" {
		return nil
	}

	data := url.Values{}
	data.Set("grant_type", "client_credentials")

	req, err := http.NewRequestWithContext(ctx, "POST", "https://accounts.spotify.com/api/token", strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}

	req.SetBasicAuth(c.clientID, c.clientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("spotify auth failed: %s", resp.Status)
	}

	var auth authResponse
	if err := json.NewDecoder(resp.Body).Decode(&auth); err != nil {
		return err
	}

	c.token = auth.AccessToken
	c.tokenExpiry = time.Now().Add(time.Duration(auth.ExpiresIn) * time.Second)
	return nil
}

func (c *Client) GetPlaylist(ctx context.Context, playlistID string) (*models.Playlist, error) {
	if err := c.authenticate(ctx); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://api.spotify.com/v1/playlists/%s?fields=id,name,snapshot_id", playlistID)
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		SnapshotID string `json:"snapshot_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &models.Playlist{
		SpotifyID:      result.ID,
		Name:           result.Name,
		LastSnapshotID: result.SnapshotID,
	}, nil
}

func (c *Client) GetPlaylistTracks(ctx context.Context, playlistID string) ([]models.Track, error) {
	if err := c.authenticate(ctx); err != nil {
		return nil, err
	}

	var tracks []models.Track
	nextURL := fmt.Sprintf("https://api.spotify.com/v1/playlists/%s/tracks?fields=next,items(track(id,name,artists(name)))", playlistID)

	for nextURL != "" {
		req, _ := http.NewRequestWithContext(ctx, "GET", nextURL, nil)
		req.Header.Set("Authorization", "Bearer "+c.token)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}

		var result struct {
			Next  string `json:"next"`
			Items []struct {
				Track struct {
					ID      string `json:"id"`
					Name    string `json:"name"`
					Artists []struct {
						Name string `json:"name"`
					} `json:"artists"`
				} `json:"track"`
			} `json:"items"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			resp.Body.Close()
			return nil, err
		}
		resp.Body.Close()

		for _, item := range result.Items {
			artistNames := make([]string, len(item.Track.Artists))
			for i, a := range item.Track.Artists {
				artistNames[i] = a.Name
			}
			tracks = append(tracks, models.Track{
				SpotifyID: item.Track.ID,
				Title:     item.Track.Name,
				Artist:    strings.Join(artistNames, ", "),
			})
		}
		nextURL = result.Next
	}

	return tracks, nil
}
