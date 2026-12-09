package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

const spotifyRedirect = "http://127.0.0.1:8888/callback"

func spotifyFromEnv() *spotify {
	s := &spotify{
		clientID:     os.Getenv("SPOTIFY_CLIENT_ID"),
		clientSecret: os.Getenv("SPOTIFY_CLIENT_SECRET"),
		refreshToken: os.Getenv("SPOTIFY_REFRESH_TOKEN"),
	}
	if s.clientID == "" || s.clientSecret == "" || s.refreshToken == "" {
		return nil
	}
	return s
}

// spotifyAuth runs the authorization code flow once on this machine and prints
// the refresh token to store as the SPOTIFY_REFRESH_TOKEN secret
func spotifyAuth() error {
	s := &spotify{clientID: os.Getenv("SPOTIFY_CLIENT_ID"), clientSecret: os.Getenv("SPOTIFY_CLIENT_SECRET")}
	if s.clientID == "" || s.clientSecret == "" {
		return errors.New("set SPOTIFY_CLIENT_ID and SPOTIFY_CLIENT_SECRET first")
	}
	buf := make([]byte, 16)
	rand.Read(buf)
	state := hex.EncodeToString(buf)

	done := make(chan error, 1)
	srv := &http.Server{Addr: "127.0.0.1:8888"}
	http.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("state") != state {
			http.Error(w, "state mismatch", http.StatusBadRequest)
			return
		}
		if e := q.Get("error"); e != "" {
			fmt.Fprintln(w, "Spotify said:", e)
			done <- errors.New(e)
			return
		}
		res, err := s.token(url.Values{"grant_type": {"authorization_code"}, "code": {q.Get("code")}, "redirect_uri": {spotifyRedirect}})
		if err != nil {
			fmt.Fprintln(w, err)
			done <- err
			return
		}
		fmt.Fprintln(w, "Done, go back to the terminal.")
		fmt.Printf("\nSPOTIFY_REFRESH_TOKEN=%v\n", res["refresh_token"])
		done <- nil
	})
	go srv.ListenAndServe()
	defer srv.Shutdown(context.Background())

	u := "https://accounts.spotify.com/authorize?" + url.Values{
		"client_id":     {s.clientID},
		"response_type": {"code"},
		"redirect_uri":  {spotifyRedirect},
		"scope":         {spotifyScopes},
		"state":         {state},
	}.Encode()
	fmt.Println("Open this link and allow access:")
	fmt.Println(u)
	return <-done
}
