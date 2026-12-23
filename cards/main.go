package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

const (
	githubUser = "mochensky"
)

func main() {
	out := flag.String("out", "dist", "directory to write the cards to")
	auth := flag.Bool("spotify-auth", false, "log in to Spotify once and print a refresh token")
	flag.Parse()

	if *auth {
		if err := spotifyAuth(); err != nil {
			log.Fatal(err)
		}
		return
	}

	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	gh := &github{token: os.Getenv("GITHUB_TOKEN")}
	// a token that also reads private repositories, only used to count lines and commits
	private := gh
	if t := os.Getenv("LINES_TOKEN"); t != "" {
		private = &github{token: t}
	}
	now := time.Now().UTC()

	failed := false
	run := func(name string, draw func() (string, error)) {
		svg, err := draw()
		if err != nil {
			log.Printf("%s: %v", name, err)
			failed = true
			return
		}
		if err := os.WriteFile(filepath.Join(*out, name), []byte(svg), 0o644); err != nil {
			log.Printf("%s: %v", name, err)
			failed = true
			return
		}
		fmt.Println("wrote", name)
	}

	run("activity.svg", func() (string, error) {
		items, err := gh.activity(now)
		if err != nil {
			return "", err
		}
		return drawActivity(items), nil
	})

	run("stats.svg", func() (string, error) {
		cal, err := gh.calendar()
		if err != nil {
			return "", err
		}
		p, err := gh.profile()
		if err != nil {
			return "", err
		}
		p.Commits, err = private.commitCount()
		if err != nil {
			return "", err
		}
		lines, err := private.lines(now)
		if err != nil {
			return "", err
		}
		return drawStatsSection(cal, lines, p, now), nil
	})

	for _, key := range []string{"telegram", "discord", "youtube", "modrinth"} {
		run("badge-"+key+".svg", func() (string, error) { return drawBadge(key), nil })
	}
	for _, row := range stackIcons {
		for _, ic := range row {
			run("stack-"+ic.key+".svg", func() (string, error) { return drawStackIcon(ic), nil })
		}
	}

	if failed {
		os.Exit(1)
	}
}
