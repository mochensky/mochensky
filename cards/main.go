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
	flag.Parse()

	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	gh := &github{token: os.Getenv("GITHUB_TOKEN")}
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

	run("world.svg", func() (string, error) {
		cal, err := gh.calendar()
		if err != nil {
			return "", err
		}
		return drawWorld(cal), nil
	})
	run("activity.svg", func() (string, error) {
		items, err := gh.activity(now)
		if err != nil {
			return "", err
		}
		return drawActivity(items), nil
	})

	if failed {
		os.Exit(1)
	}
}
