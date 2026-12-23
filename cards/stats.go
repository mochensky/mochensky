package main

import (
	"fmt"
	"strings"
	"time"
)

const (
	smallW = (contribW - gap) / 2 // two cards side by side
	smallH = 232.0
)

func number(n int) string {
	s := fmt.Sprint(n)
	if n < 10000 {
		return s
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func drawStats(p *profile) string {
	rows := []struct {
		icon, label string
		value       int
	}{
		{"star", "Stars earned", p.Stars},
		{"commit", "Commits", p.Commits},
		{"pull-request", "Pull requests", p.PRs},
		{"issue", "Issues", p.Issues},
		{"repo", "Public repositories", p.Repos},
		{"people", "Followers", p.Followers},
	}

	var b strings.Builder
	svgOpen(&b, smallW, smallH, "GitHub stats")
	b.WriteString(`<style>` + baseStyle + `</style>`)
	card(&b, smallW, smallH)
	top := cardHeader(&b, smallW, "Overview")

	for i, r := range rows {
		cy := top + 26 + float64(i)*27
		b.WriteString(`<g>`)
		icon(&b, r.icon, 16, cy-8, 16, mutedColor)
		fmt.Fprintf(&b, `<text class="t" x="42" y="%g" font-size="14" fill="%s">%s</text>`, cy+5, mutedColor, esc(r.label))
		fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="14" font-weight="600" text-anchor="end" fill="%s">%s</text>`, smallW-16, cy+5, fgColor, number(r.value))
		b.WriteString(`</g>`)
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func drawLanguages(p *profile) string {
	const shown = 8
	langs := p.Languages
	total := 0
	for _, l := range langs {
		total += l.Size
	}
	if len(langs) > shown {
		langs = langs[:shown]
	}

	var b strings.Builder
	svgOpen(&b, smallW, smallH, "Most used languages")
	b.WriteString(`<style>` + baseStyle + `
@media (prefers-reduced-motion:reduce){.sheen{display:none}}</style>`)
	card(&b, smallW, smallH)
	top := cardHeader(&b, smallW, "Languages")

	if total == 0 {
		fmt.Fprintf(&b, `<text class="t" x="16" y="%g" font-size="14" fill="%s">No public code yet.</text></svg>`, top+34, mutedColor)
		return b.String()
	}

	barX, barY, barW, barH := 16.0, top+22, smallW-32, 8.0
	fmt.Fprintf(&b, `<defs><clipPath id="bar"><rect x="%g" y="%g" width="%g" height="%g" rx="4"/></clipPath>`, barX, barY, barW, barH)
	b.WriteString(`<linearGradient id="sheen"><stop offset="0" stop-color="#fff" stop-opacity="0"/><stop offset=".5" stop-color="#fff" stop-opacity=".22"/><stop offset="1" stop-color="#fff" stop-opacity="0"/></linearGradient></defs>`)
	b.WriteString(`<g clip-path="url(#bar)"><g>`)
	gap := 2.0
	avail := barW - gap*float64(len(langs)-1)
	x := barX
	for i, l := range langs {
		w := avail * float64(l.Size) / float64(total)
		if i == len(langs)-1 {
			w = barX + barW - x
		}
		fmt.Fprintf(&b, `<rect x="%.2f" y="%g" width="%.2f" height="%g" fill="%s"/>`, x, barY, max(w, 1), barH, l.Color)
		x += w + gap
	}
	b.WriteString(`</g>`)
	fmt.Fprintf(&b, `<rect class="sheen" x="%g" y="%g" width="120" height="%g" fill="url(#sheen)"><animate attributeName="x" values="%g;%g;%g" keyTimes="0;.3;1" dur="9s" begin="1.4s" repeatCount="indefinite"/></rect>`,
		barX-120, barY, barH, barX-120, barX+barW, barX+barW)
	b.WriteString(`</g>`)

	colW := (smallW - 32) / 2
	for i, l := range langs {
		col, row := i/4, i%4
		lx := 16 + float64(col)*colW
		cy := barY + 40 + float64(row)*30
		pct := fmt.Sprintf("%.1f%%", 100*float64(l.Size)/float64(total))
		if pct == "0.0%" {
			pct = "<0.1%"
		}
		name := fit(l.Name, colW-70, 14)
		b.WriteString(`<g>`)
		fmt.Fprintf(&b, `<circle cx="%g" cy="%g" r="4" fill="%s"/>`, lx+4, cy, l.Color)
		fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="14" fill="%s"><tspan font-weight="600" fill="%s">%s</tspan><tspan dx="6">%s</tspan></text>`,
			lx+16, cy+5, mutedColor, fgColor, esc(name), esc(pct))
		b.WriteString(`</g>`)
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// drawStatsSection stacks the contribution calendar, the lines chart, the streak cards and the
// overview and languages cards into one image, so all of them line up exactly
func drawStatsSection(cal *calendar, lines []lineDay, p *profile, now time.Time) string {
	parts := []string{drawContributions(cal, now), drawLines(lines), drawStreaks(cal)}
	var row strings.Builder
	fmt.Fprintf(&row, `<svg xmlns="http://www.w3.org/2000/svg" width="%g" height="%g">`, contribW, smallH)
	fmt.Fprintf(&row, `<svg x="0" y="0" width="%g" height="%g">%s</svg>`, smallW, smallH, inner(drawStats(p)))
	fmt.Fprintf(&row, `<svg x="%g" y="0" width="%g" height="%g">%s</svg>`, contribW-smallW, smallW, smallH, inner(drawLanguages(p)))
	row.WriteString(`</svg>`)
	parts = append(parts, row.String())

	var body strings.Builder
	y := 0.0
	for i, part := range parts {
		if i > 0 {
			y += gap
		}
		h := height(part)
		fmt.Fprintf(&body, `<svg x="0" y="%g" width="%g" height="%g">%s</svg>`, y, contribW, h, inner(part))
		y += h
	}
	var b strings.Builder
	svgOpen(&b, contribW, y, "GitHub stats")
	b.WriteString(body.String())
	b.WriteString(`</svg>`)
	return b.String()
}

// height reads the height attribute of an SVG's root element
func height(svg string) float64 {
	var h float64
	if i := strings.Index(svg, ` height="`); i >= 0 {
		fmt.Sscanf(svg[i+9:], "%g", &h)
	}
	return h
}

// inner strips the outer <svg> element of a card
func inner(svg string) string {
	return svg[strings.Index(svg, ">")+1 : strings.LastIndex(svg, "</svg>")]
}
