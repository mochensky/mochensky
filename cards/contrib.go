package main

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"
)

const (
	contribW = 840.0
	labelW   = 32.0
	pad      = 16.0
	gridTop  = 72.0

	drops      = 4    // ripples per loop
	dropCycle  = 18.0 // seconds before the loop repeats
	dropSpread = 0.45 // share of the loop one ripple takes to fade out
)

func levelIndex(level string) int {
	switch level {
	case "FIRST_QUARTILE":
		return 1
	case "SECOND_QUARTILE":
		return 2
	case "THIRD_QUARTILE":
		return 3
	case "FOURTH_QUARTILE":
		return 4
	}
	return 0
}

type drop struct {
	x, y, r float64
}

// pickDrops scatters ripple origins over the grid, keeping consecutive ones apart
func pickDrops(rng *rand.Rand, x0, y0, w, h float64) []drop {
	var out []drop
	for i := 0; i < drops; i++ {
		var best drop
		bestDist := -1.0
		for try := 0; try < 8; try++ {
			d := drop{x: x0 + rng.Float64()*w, y: y0 + rng.Float64()*h, r: 260 + rng.Float64()*140}
			dist := math.Inf(1)
			if len(out) > 0 {
				p := out[len(out)-1]
				dist = math.Hypot(d.x-p.x, d.y-p.y)
			}
			if dist > bestDist {
				best, bestDist = d, dist
			}
		}
		out = append(out, best)
	}
	return out
}

func drawContributions(cal *calendar, now time.Time) string {
	weeks := len(cal.Weeks)
	gridX := pad + labelW
	step := (contribW - gridX - pad) / float64(weeks)
	cell := math.Round((step-3)*10) / 10
	gridH := 7*step - (step - cell)
	height := gridTop + gridH + 40

	sum := summarize(cal)

	var b strings.Builder
	svgOpen(&b, contribW, height, "Contributions")
	b.WriteString(`<style>` + baseStyle + `
.c{stroke:#fff;stroke-opacity:.05}
@media (prefers-reduced-motion:reduce){.glow{display:none}}</style>`)
	card(&b, contribW, height)

	// header
	fmt.Fprintf(&b, `<text class="t" x="%g" y="34" font-size="16" fill="%s">%s contributions in the last year</text>`, pad, fgColor, number(cal.Total))

	// month labels
	lastLabel := -3
	prevMonth := ""
	for w, wk := range cal.Weeks {
		if len(wk) == 0 {
			continue
		}
		t, _ := time.Parse("2006-01-02", wk[0].Date)
		m := t.Format("Jan")
		if m != prevMonth {
			if prevMonth != "" && w-lastLabel >= 3 && w < weeks-1 {
				fmt.Fprintf(&b, `<text class="t" x="%.1f" y="%g" font-size="12" fill="%s">%s</text>`, gridX+float64(w)*step, gridTop-9, fgColor, m)
				lastLabel = w
			}
			prevMonth = m
		}
	}
	for _, r := range []struct {
		row  int
		name string
	}{{1, "Mon"}, {3, "Wed"}, {5, "Fri"}} {
		fmt.Fprintf(&b, `<text class="t" x="%g" y="%.1f" font-size="12" fill="%s">%s</text>`, pad, gridTop+float64(r.row)*step+cell/2+4, fgColor, r.name)
	}

	// cells, drawn twice: the calendar itself and a brighter copy that the ripples reveal
	var base, lit strings.Builder
	for w, wk := range cal.Weeks {
		base.WriteString(`<g>`)
		for _, d := range wk {
			x := gridX + float64(w)*step
			y := gridTop + float64(d.Week)*step
			lvl := levelIndex(d.Level)
			fmt.Fprintf(&base, `<rect class="c" x="%.1f" y="%.1f" width="%g" height="%g" rx="2.5" fill="%s"/>`, x, y, cell, cell, levels[lvl])
			fmt.Fprintf(&lit, `<rect x="%.1f" y="%.1f" width="%g" height="%g" rx="2.5" fill="%s"/>`, x, y, cell, cell, glow[lvl])
		}
		base.WriteString(`</g>`)
	}
	b.WriteString(base.String())

	rng := rand.New(rand.NewSource(now.Unix() / 3600))
	gridW := float64(weeks) * step
	b.WriteString(`<defs><radialGradient id="ring">` +
		`<stop offset="0" stop-color="#fff" stop-opacity="0"/>` +
		`<stop offset=".45" stop-color="#fff" stop-opacity=".08"/>` +
		`<stop offset=".78" stop-color="#fff" stop-opacity=".9"/>` +
		`<stop offset=".88" stop-color="#fff" stop-opacity=".55"/>` +
		`<stop offset="1" stop-color="#fff" stop-opacity="0"/>` +
		`</radialGradient>`)
	fmt.Fprintf(&b, `<mask id="drops" maskUnits="userSpaceOnUse" x="0" y="0" width="%g" height="%g">`, contribW, height)
	for i, d := range pickDrops(rng, gridX, gridTop, gridW, gridH) {
		begin := 1.2 + float64(i)*dropCycle/drops
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="0" fill="url(#ring)">`, d.x, d.y)
		fmt.Fprintf(&b, `<animate attributeName="r" values="0;%.0f;%.0f" keyTimes="0;%g;1" calcMode="spline" keySplines=".3 .55 .4 1;0 0 1 1" dur="%gs" begin="%.2fs" repeatCount="indefinite"/>`,
			d.r, d.r, dropSpread, dropCycle, begin)
		fmt.Fprintf(&b, `<animate attributeName="opacity" values="0;.9;.75;0;0" keyTimes="0;%g;%g;%g;1" calcMode="spline" keySplines=".4 0 .6 1;.4 0 .6 1;.4 0 .6 1;0 0 1 1" dur="%gs" begin="%.2fs" repeatCount="indefinite"/>`,
			dropSpread*0.12, dropSpread*0.45, dropSpread, dropCycle, begin)
		b.WriteString(`</circle>`)
	}
	b.WriteString(`</mask></defs>`)
	fmt.Fprintf(&b, `<g class="glow" mask="url(#drops)">%s</g>`, lit.String())

	// legend
	footY := gridTop + gridH + 22
	fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="12" fill="%s">%s - %s</text>`, gridX, footY, mutedColor, sum.from.Format("Jan 2, 2006"), sum.to.Format("Jan 2, 2006"))
	legendX := contribW - pad - 30 - 5*(cell+3)
	fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="12" text-anchor="end" fill="%s">Less</text>`, legendX-6, footY, mutedColor)
	for i, c := range levels {
		fmt.Fprintf(&b, `<rect class="c" x="%.1f" y="%.1f" width="%g" height="%g" rx="2.5" fill="%s"/>`, legendX+float64(i)*(cell+3), footY-cell+2, cell, cell, c)
	}
	fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="12" fill="%s">More</text>`, legendX+5*(cell+3)+3, footY, mutedColor)

	b.WriteString(`</svg>`)
	return b.String()
}

const (
	tileH = 96.0
	gap   = 16.0 // between the cards of the stats section
)

// drawStreaks renders the streak and activity facts as a row of small cards
func drawStreaks(cal *calendar) string {
	sum := summarize(cal)
	var b strings.Builder
	svgOpen(&b, contribW, tileH, "Streaks")
	b.WriteString(`<style>` + baseStyle + `
.hot{animation:hot 2.6s ease-in-out infinite}
@keyframes hot{50%{opacity:.55}}
@media (prefers-reduced-motion:reduce){.hot{animation:none}}</style>`)
	tilesY := 0.0
	curNote := "nothing yet today"
	if sum.cur > 0 {
		curNote = "since " + sum.curFrom.Format("Jan 2")
	}
	longNote := "—"
	if sum.longest > 0 {
		longNote = dateRange(sum.longFrom, sum.longTo)
	}
	bestNote := "—"
	if sum.best > 0 {
		bestNote = "contributions on " + sum.bestDay.Format("Jan 2")
	}
	tiles := []struct {
		icon, label, value, note, color string
		hot                             bool
	}{
		{"flame", "Current streak", plural(sum.cur, "day"), curNote, streakColor(sum.cur), sum.cur > 0},
		{"calendar", "Longest streak", plural(sum.longest, "day"), longNote, "#a371f7", false},
		{"star", "Best day", number(sum.best), bestNote, "#e3b341", false},
		{"pulse", "Active days", number(sum.active), fmt.Sprintf("out of %d days", sum.days), accent, false},
	}
	tileW := (contribW - gap*float64(len(tiles)-1)) / float64(len(tiles))
	for i, t := range tiles {
		x := float64(i) * (tileW + gap)
		b.WriteString(`<g>`)
		fmt.Fprintf(&b, `<rect x="%.1f" y="%g" width="%.1f" height="%g" rx="6" fill="%s" stroke="%s"/>`, x+.5, tilesY+.5, tileW-1, tileH-1, bgColor, border)
		if t.hot {
			b.WriteString(`<g class="hot">`)
		}
		icon(&b, t.icon, x+14, tilesY+13, 16, t.color)
		if t.hot {
			b.WriteString(`</g>`)
		}
		fmt.Fprintf(&b, `<text class="t" x="%.1f" y="%g" font-size="12" fill="%s">%s</text>`, x+38, tilesY+25, mutedColor, esc(t.label))
		fmt.Fprintf(&b, `<text class="t" x="%.1f" y="%g" font-size="22" font-weight="600" fill="%s">%s</text>`, x+14, tilesY+56, fgColor, esc(t.value))
		fmt.Fprintf(&b, `<text class="t" x="%.1f" y="%g" font-size="12" fill="%s">%s</text>`, x+14, tilesY+76, mutedColor, esc(fit(t.note, tileW-28, 12)))
		b.WriteString(`</g>`)
	}

	b.WriteString(`</svg>`)
	return b.String()
}

type summary struct {
	cur, longest, best, active, days int
	curFrom, longFrom, longTo        time.Time
	bestDay, from, to                time.Time
}

func summarize(cal *calendar) summary {
	var days []day
	for _, wk := range cal.Weeks {
		days = append(days, wk...)
	}
	var s summary
	s.days = len(days)
	date := func(d day) time.Time {
		t, _ := time.Parse("2006-01-02", d.Date)
		return t
	}
	if len(days) == 0 {
		return s
	}
	s.from, s.to = date(days[0]), date(days[len(days)-1])

	run := 0
	for i, d := range days {
		if d.Count > s.best {
			s.best, s.bestDay = d.Count, date(d)
		}
		if d.Count == 0 {
			run = 0
			continue
		}
		s.active++
		run++
		if run > s.longest {
			s.longest = run
			s.longFrom, s.longTo = date(days[i-run+1]), date(d)
		}
	}
	// today without contributions yet does not break the streak
	end := len(days) - 1
	if days[end].Count == 0 {
		end--
	}
	for i := end; i >= 0 && days[i].Count > 0; i-- {
		s.cur++
		s.curFrom = date(days[i])
	}
	return s
}

// streakColor heats the flame up as the streak grows
func streakColor(days int) string {
	switch {
	case days == 0:
		return mutedColor
	case days < 3:
		return "#3fb950" // green
	case days < 7:
		return "#e3b341" // yellow
	case days < 14:
		return "#f0883e" // orange
	default:
		return "#f85149" // red
	}
}

func dateRange(a, b time.Time) string {
	if a.Equal(b) {
		return a.Format("Jan 2")
	}
	if a.Month() == b.Month() && a.Year() == b.Year() {
		return fmt.Sprintf("%s - %d", a.Format("Jan 2"), b.Day())
	}
	return fmt.Sprintf("%s - %s", a.Format("Jan 2"), b.Format("Jan 2"))
}

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}
