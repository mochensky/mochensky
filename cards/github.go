package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"
)

type github struct {
	token string
}

func (g *github) query(q string, vars map[string]any, out any) error {
	body, _ := json.Marshal(map[string]any{"query": q, "variables": vars})
	req, err := http.NewRequest("POST", "https://api.github.com/graphql", bytes.NewReader(body))
	if err != nil {
		return err
	}
	if g.token != "" {
		req.Header.Set("Authorization", "bearer "+g.token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("github graphql: %s", resp.Status)
	}
	var env struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return err
	}
	if len(env.Errors) > 0 {
		return fmt.Errorf("github graphql: %s", env.Errors[0].Message)
	}
	return json.Unmarshal(env.Data, out)
}

type day struct {
	Date  string `json:"date"`
	Count int    `json:"contributionCount"`
	Level string `json:"contributionLevel"`
	Week  int    `json:"weekday"`
}

type calendar struct {
	Total int
	Weeks [][]day
}

func (g *github) calendar() (*calendar, error) {
	var res struct {
		User struct {
			Contributions struct {
				Calendar struct {
					Total int `json:"totalContributions"`
					Weeks []struct {
						Days []day `json:"contributionDays"`
					} `json:"weeks"`
				} `json:"contributionCalendar"`
			} `json:"contributionsCollection"`
		} `json:"user"`
	}
	err := g.query(`query($login: String!) {
  user(login: $login) {
    contributionsCollection {
      contributionCalendar {
        totalContributions
        weeks { contributionDays { date contributionCount contributionLevel weekday } }
      }
    }
  }
}`, map[string]any{"login": githubUser}, &res)
	if err != nil {
		return nil, err
	}
	c := res.User.Contributions.Calendar
	cal := &calendar{Total: c.Total}
	for _, w := range c.Weeks {
		cal.Weeks = append(cal.Weeks, w.Days)
	}
	return cal, nil
}

type activityItem struct {
	At    time.Time
	Kind  string
	Repo  string
	Extra string
	Count int
}

func (g *github) activity(now time.Time) ([]activityItem, error) {
	since := now.AddDate(0, 0, -90)
	var res struct {
		User struct {
			ID    string `json:"id"`
			Repos struct {
				Nodes []struct {
					Name      string    `json:"name"`
					IsFork    bool      `json:"isFork"`
					CreatedAt time.Time `json:"createdAt"`
					Releases  struct {
						Nodes []struct {
							Tag         string    `json:"tagName"`
							PublishedAt time.Time `json:"publishedAt"`
							IsDraft     bool      `json:"isDraft"`
							IsPre       bool      `json:"isPrerelease"`
						} `json:"nodes"`
					} `json:"releases"`
					Branch *struct {
						Target struct {
							History struct {
								Nodes []struct {
									Date   time.Time `json:"committedDate"`
									Author struct {
										User *struct {
											Login string `json:"login"`
										} `json:"user"`
									} `json:"author"`
								} `json:"nodes"`
							} `json:"history"`
						} `json:"target"`
					} `json:"defaultBranchRef"`
				} `json:"nodes"`
			} `json:"repositories"`
		} `json:"user"`
	}
	err := g.query(`query($login: String!, $since: GitTimestamp!) {
  user(login: $login) {
    id
    repositories(first: 15, privacy: PUBLIC, ownerAffiliations: OWNER, orderBy: {field: PUSHED_AT, direction: DESC}) {
      nodes {
        name isFork createdAt
        releases(first: 5, orderBy: {field: CREATED_AT, direction: DESC}) {
          nodes { tagName publishedAt isDraft isPrerelease }
        }
        defaultBranchRef {
          target {
            ... on Commit {
              history(first: 100, since: $since) {
                nodes { committedDate author { user { login } } }
              }
            }
          }
        }
      }
    }
  }
}`, map[string]any{"login": githubUser, "since": since.Format(time.RFC3339)}, &res)
	if err != nil {
		return nil, err
	}

	var items []activityItem
	for _, r := range res.User.Repos.Nodes {
		if r.IsFork || r.Name == githubUser {
			continue
		}
		if r.CreatedAt.After(since) {
			items = append(items, activityItem{At: r.CreatedAt, Kind: "created", Repo: r.Name})
		}
		for _, rel := range r.Releases.Nodes {
			if rel.IsDraft || rel.IsPre || rel.PublishedAt.Before(since) {
				continue
			}
			items = append(items, activityItem{At: rel.PublishedAt, Kind: "release", Repo: r.Name, Extra: rel.Tag})
		}
		if r.Branch == nil {
			continue
		}
		days := map[string]*activityItem{}
		for _, c := range r.Branch.Target.History.Nodes {
			if c.Author.User == nil || c.Author.User.Login != githubUser {
				continue
			}
			key := c.Date.Format("2006-01-02")
			it := days[key]
			if it == nil {
				it = &activityItem{At: c.Date, Kind: "commits", Repo: r.Name}
				days[key] = it
			}
			it.Count++
			if c.Date.After(it.At) {
				it.At = c.Date
			}
		}
		for _, it := range days {
			items = append(items, *it)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].At.After(items[j].At) })
	if len(items) > 6 {
		items = items[:6]
	}
	return items, nil
}
