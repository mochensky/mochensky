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

// query retries when GitHub itself fails, which heavy queries hit now and then
func (g *github) query(q string, vars map[string]any, out any) error {
	for try := 1; ; try++ {
		retry, err := g.queryOnce(q, vars, out)
		if err == nil || !retry || try == 4 {
			return err
		}
		time.Sleep(time.Duration(try) * 2 * time.Second)
	}
}

func (g *github) queryOnce(q string, vars map[string]any, out any) (retry bool, err error) {
	body, _ := json.Marshal(map[string]any{"query": q, "variables": vars})
	req, err := http.NewRequest("POST", "https://api.github.com/graphql", bytes.NewReader(body))
	if err != nil {
		return false, err
	}
	if g.token != "" {
		req.Header.Set("Authorization", "bearer "+g.token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return true, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode >= 500, fmt.Errorf("github graphql: %s", resp.Status)
	}
	var env struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return true, err
	}
	if len(env.Errors) > 0 {
		return false, fmt.Errorf("github graphql: %s", env.Errors[0].Message)
	}
	return false, json.Unmarshal(env.Data, out)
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

type language struct {
	Name  string
	Color string
	Size  int
}

type profile struct {
	Stars     int
	Commits   int
	PRs       int
	Issues    int
	Repos     int
	Followers int
	Languages []language
}

func (g *github) profile() (*profile, error) {
	var res struct {
		User struct {
			Followers    struct{ TotalCount int } `json:"followers"`
			PullRequests struct{ TotalCount int } `json:"pullRequests"`
			Issues       struct{ TotalCount int } `json:"issues"`
			Repos        struct {
				TotalCount int `json:"totalCount"`
				Nodes      []struct {
					Stars     int `json:"stargazerCount"`
					Languages struct {
						Edges []struct {
							Size int `json:"size"`
							Node struct {
								Name  string `json:"name"`
								Color string `json:"color"`
							} `json:"node"`
						} `json:"edges"`
					} `json:"languages"`
				} `json:"nodes"`
			} `json:"repositories"`
		} `json:"user"`
	}
	err := g.query(`query($login: String!) {
  user(login: $login) {
    followers { totalCount }
    pullRequests { totalCount }
    issues { totalCount }
    repositories(first: 100, ownerAffiliations: OWNER, isFork: false, privacy: PUBLIC) {
      totalCount
      nodes {
        stargazerCount
        languages(first: 10, orderBy: {field: SIZE, direction: DESC}) {
          edges { size node { name color } }
        }
      }
    }
  }
}`, map[string]any{"login": githubUser}, &res)
	if err != nil {
		return nil, err
	}
	u := res.User
	p := &profile{
		Followers: u.Followers.TotalCount,
		PRs:       u.PullRequests.TotalCount,
		Issues:    u.Issues.TotalCount,
		Repos:     u.Repos.TotalCount,
	}
	sizes := map[string]*language{}
	for _, r := range u.Repos.Nodes {
		p.Stars += r.Stars
		for _, e := range r.Languages.Edges {
			l := sizes[e.Node.Name]
			if l == nil {
				l = &language{Name: e.Node.Name, Color: e.Node.Color}
				sizes[e.Node.Name] = l
			}
			l.Size += e.Size
		}
	}
	for _, l := range sizes {
		if l.Color == "" {
			l.Color = mutedColor
		}
		p.Languages = append(p.Languages, *l)
	}
	sort.Slice(p.Languages, func(i, j int) bool { return p.Languages[i].Size > p.Languages[j].Size })

	p.Commits, err = g.commitCount()
	if err != nil {
		return nil, err
	}
	return p, nil
}

// commitCount counts every public commit authored by the user, across all repositories
func (g *github) commitCount() (int, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/search/commits?per_page=1&q=author:"+githubUser, nil)
	if err != nil {
		return 0, err
	}
	if g.token != "" {
		req.Header.Set("Authorization", "bearer "+g.token)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("commit search: %s", resp.Status)
	}
	var res struct {
		Total int `json:"total_count"`
	}
	err = json.NewDecoder(resp.Body).Decode(&res)
	return res.Total, err
}
