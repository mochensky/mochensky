package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// The Spotify card itself is drawn live by the Cloudflare Worker in spotify-worker.
// This side only helps to get the refresh token it needs, see spotify_auth.go.

const spotifyScopes = "user-read-currently-playing user-read-recently-played user-top-read"

type spotify struct {
	clientID, clientSecret string
}

func (s *spotify) token(form url.Values) (map[string]any, error) {
	req, err := http.NewRequest("POST", "https://accounts.spotify.com/api/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(s.clientID, s.clientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var res map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("spotify token: %s %v", resp.Status, res["error_description"])
	}
	return res, nil
}
