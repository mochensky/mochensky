package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	linesDays  = 90
	linesTop   = 78.0
	linesPlotH = 300.0
	addColor   = "#2ea043"
	delColor   = "#da3633"
)

type lineDay struct {
	Date           time.Time
	Added, Deleted int
}

type commitHistory struct {
	Target struct {
		History struct {
			Page struct {
				More bool   `json:"hasNextPage"`
				End  string `json:"endCursor"`
			} `json:"pageInfo"`
			Nodes []struct {
				OID       string `json:"oid"`
				Additions int    `json:"additions"`
				Deletions int    `json:"deletions"`
				Parents   struct {
					TotalCount int `json:"totalCount"`
				} `json:"parents"`
				Author struct {
					Date string `json:"date"`
					User *struct {
						Login string `json:"login"`
					} `json:"user"`
				} `json:"author"`
			} `json:"nodes"`
		} `json:"history"`
	} `json:"target"`
}

const historyFields = `
  pageInfo { hasNextPage endCursor }
  nodes { oid additions deletions parents { totalCount } author { date user { login } } }`

// lines sums added and deleted lines per day over every own repository the token can see
func (g *github) lines(now time.Time) ([]lineDay, error) {
	today := now.Truncate(24 * time.Hour)
	out := make([]lineDay, linesDays)
	index := map[string]int{}
	for i := range out {
		out[i].Date = today.AddDate(0, 0, i-linesDays+1)
		index[out[i].Date.Format("2006-01-02")] = i
	}
	since := out[0].Date.AddDate(0, 0, -1).Format(time.RFC3339)

	type repo struct {
		Name   string         `json:"name"`
		Branch *commitHistory `json:"defaultBranchRef"`
	}
	var repos []repo
	// a few repositories at a time, all of them at once can time out
	for after := (*string)(nil); ; {
		var res struct {
			User struct {
				Repos struct {
					Page struct {
						More bool   `json:"hasNextPage"`
						End  string `json:"endCursor"`
					} `json:"pageInfo"`
					Nodes []repo `json:"nodes"`
				} `json:"repositories"`
			} `json:"user"`
		}
		err := g.query(`query($login: String!, $since: GitTimestamp!, $after: String) {
  user(login: $login) {
    repositories(first: 8, after: $after, ownerAffiliations: OWNER, isFork: false, orderBy: {field: CREATED_AT, direction: DESC}) {
      pageInfo { hasNextPage endCursor }
      nodes {
        name
        defaultBranchRef { target { ... on Commit { history(first: 50, since: $since) {`+historyFields+` } } } }
      }
    }
  }
}`, map[string]any{"login": githubUser, "since": since, "after": after}, &res)
		if err != nil {
			return nil, err
		}
		repos = append(repos, res.User.Repos.Nodes...)
		if !res.User.Repos.Page.More {
			break
		}
		after = &res.User.Repos.Page.End
	}

	seen := map[string]bool{}
	for _, r := range repos {
		for branch := r.Branch; branch != nil; {
			h := branch.Target.History
			for _, c := range h.Nodes {
				// a merge repeats the lines of the commits it brings in
				if seen[c.OID] || c.Parents.TotalCount > 1 || c.Author.User == nil || c.Author.User.Login != githubUser {
					continue
				}
				seen[c.OID] = true
				// the date in the author's own time zone, like the calendar
				date, _, _ := strings.Cut(c.Author.Date, "T")
				if i, ok := index[date]; ok {
					out[i].Added += c.Additions
					out[i].Deleted += c.Deletions
				}
			}
			if !h.Page.More {
				break
			}
			var next struct {
				Repo struct {
					Branch *commitHistory `json:"defaultBranchRef"`
				} `json:"repository"`
			}
			err := g.query(`query($login: String!, $name: String!, $since: GitTimestamp!, $after: String!) {
  repository(owner: $login, name: $name) {
    defaultBranchRef { target { ... on Commit { history(first: 50, since: $since, after: $after) {`+historyFields+` } } } }
  }
}`, map[string]any{"login": githubUser, "name": r.Name, "since": since, "after": h.Page.End}, &next)
			if err != nil {
				// the log is public, so it must not name a private repository
				return nil, errors.New("could not load older commits of a repository")
			}
			branch = next.Repo.Branch
		}
	}
	return out, nil
}

// short formats a number as 950, 1.2K or 198K
func short(n int) string {
	unit := func(v float64, suffix string) string {
		if v < 10 {
			return strings.TrimSuffix(fmt.Sprintf("%.1f", v), ".0") + suffix
		}
		return fmt.Sprintf("%.0f", v) + suffix
	}
	switch {
	case n >= 999500:
		return unit(float64(n)/1e6, "M")
	case n >= 1000:
		return unit(float64(n)/1e3, "K")
	}
	return fmt.Sprint(n)
}

// ceiling rounds n up to 1, 2 or 5 times a power of ten, where the axis ends
func ceiling(n int) int {
	for p := 10; ; p *= 10 {
		for _, c := range []int{p, 2 * p, 5 * p} {
			if n <= c {
				return c
			}
		}
	}
}

// drawLines renders added lines above the baseline and deleted ones below it.
// The scale is logarithmic, so a huge import does not flatten the other days.
func drawLines(days []lineDay) string {
	height := linesTop + linesPlotH + 58
	added, maxAdd, maxDel := 0, 0, 0
	for _, d := range days {
		added += d.Added
		maxAdd = max(maxAdd, d.Added)
		maxDel = max(maxDel, d.Deleted)
	}
	maxAdd, maxDel = ceiling(maxAdd), ceiling(maxDel)
	log := func(n int) float64 { return math.Log10(float64(n) + 1) }
	unit := linesPlotH / (log(maxAdd) + log(maxDel))
	base := linesTop + log(maxAdd)*unit

	gridX := pad + labelW
	step := (contribW - gridX - pad) / float64(len(days))
	barW := step - 2

	var b strings.Builder
	svgOpen(&b, contribW, height, "Lines of code per day")
	b.WriteString(`<style>` + baseStyle + `
@media (prefers-reduced-motion:reduce){.scan{display:none}}</style>`)
	card(&b, contribW, height)
	fmt.Fprintf(&b, `<text class="t" x="%g" y="34" font-size="16" fill="%s">%s lines of code added in the last %d days</text>`, pad, fgColor, number(added), len(days))

	// legend
	legendX := contribW - pad - 136
	for i, l := range []struct{ name, color string }{{"Added ↑", addColor}, {"Deleted ↓", delColor}} {
		x := legendX + float64(i)*70
		fmt.Fprintf(&b, `<rect x="%g" y="24" width="10" height="10" rx="2.5" fill="%s"/>`, x, l.color)
		fmt.Fprintf(&b, `<text class="t" x="%g" y="33" font-size="12" fill="%s">%s</text>`, x+15, mutedColor, l.name)
	}

	// grid
	grid := func(y float64, label, color string) {
		fmt.Fprintf(&b, `<line x1="%g" y1="%.1f" x2="%g" y2="%.1f" stroke="%s"/>`, gridX, y, contribW-pad, y, color)
		fmt.Fprintf(&b, `<text class="t" x="%g" y="%.1f" font-size="12" text-anchor="end" fill="%s">%s</text>`, gridX-8, y+4, mutedColor, label)
	}
	scale := func(top int, dir float64) {
		grid(base+dir*log(top)*unit, short(top), bgMuted)
		// leave out a step whose label would touch the last one
		for n := 10; (log(top)-log(n))*unit >= 18; n *= 10 {
			grid(base+dir*log(n)*unit, short(n), bgMuted)
		}
	}
	scale(maxAdd, -1)
	scale(maxDel, 1)

	// bars, rounded at the data end only
	var bars strings.Builder
	bar := func(x float64, n int, dir float64, color string) {
		if n == 0 {
			return
		}
		h := max(log(n)*unit-1, 1.5)
		r := min(2.5, h)
		y := base + dir
		fmt.Fprintf(&bars, `<path d="M%.1f %.1fv%.1fq0 %.1f %.1f %.1fh%.1fq%.1f 0 %.1f %.1fv%.1fz" fill="%s"/>`,
			x, y, dir*(h-r), dir*r, r, dir*r, barW-2*r, r, r, -dir*r, -dir*(h-r), color)
	}
	for i, d := range days {
		x := gridX + float64(i)*step + 1
		bar(x, d.Added, -1, addColor)
		bar(x, d.Deleted, 1, delColor)
	}
	b.WriteString(bars.String())
	grid(base, "0", border)

	// a soft light that passes over the bars
	b.WriteString(`<defs><linearGradient id="scan"><stop offset="0" stop-color="#fff" stop-opacity="0"/><stop offset=".5" stop-color="#fff" stop-opacity=".35"/><stop offset="1" stop-color="#fff" stop-opacity="0"/></linearGradient>`)
	fmt.Fprintf(&b, `<clipPath id="lines">%s</clipPath></defs>`, bars.String())
	fmt.Fprintf(&b, `<g class="scan" clip-path="url(#lines)"><rect x="-200" y="%g" width="200" height="%g" fill="url(#scan)"><animate attributeName="x" values="-200;%g;%g" keyTimes="0;.4;1" dur="12s" begin="1.2s" repeatCount="indefinite"/></rect></g>`,
		linesTop, linesPlotH, contribW, contribW)

	// values of the busiest days, skipping those too close to a bigger one
	var labeled []int
	for len(labeled) < 6 {
		best := -1
		for i, d := range days {
			free := d.Added > 0 && (best < 0 || d.Added > days[best].Added)
			for _, j := range labeled {
				if math.Abs(float64(i-j))*step < 44 {
					free = false
				}
			}
			if free {
				best = i
			}
		}
		if best < 0 {
			break
		}
		labeled = append(labeled, best)
		x := min(gridX+(float64(best)+.5)*step, contribW-pad-14)
		fmt.Fprintf(&b, `<text class="t" x="%.1f" y="%.1f" font-size="12" font-weight="600" text-anchor="middle" fill="%s" stroke="%s" stroke-width="8" stroke-linejoin="round" paint-order="stroke">%s</text>`,
			x, base-log(days[best].Added)*unit-7, fgColor, bgColor, short(days[best].Added))
	}

	// a date under every Monday, every other week
	axisY := linesTop + linesPlotH + 20
	mondays := 0
	for i, d := range days {
		if d.Date.Weekday() != time.Monday {
			continue
		}
		if mondays%2 == 0 && i < len(days)-3 {
			fmt.Fprintf(&b, `<text class="t" x="%.1f" y="%g" font-size="12" text-anchor="middle" fill="%s">%s</text>`, max(gridX+(float64(i)+.5)*step, gridX+16), axisY, fgColor, d.Date.Format("Jan 2"))
		}
		mondays++
	}
	footY := height - 16
	fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="12" fill="%s">%s - %s</text>`, gridX, footY, mutedColor, days[0].Date.Format("Jan 2, 2006"), days[len(days)-1].Date.Format("Jan 2, 2006"))
	b.WriteString(`</svg>`)
	return b.String()
}
