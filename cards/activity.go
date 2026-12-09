package main

import (
	"fmt"
	"strings"
)

const (
	activityW   = 840.0
	activityRow = 44.0
)

func drawActivity(items []activityItem) string {
	top := 14.0
	height := top + float64(max(len(items), 1))*activityRow + 14

	var b strings.Builder
	svgOpen(&b, activityW, height, "Recent activity")
	b.WriteString(`<style>` + baseStyle + `</style>`)
	card(&b, activityW, height)

	if len(items) == 0 {
		fmt.Fprintf(&b, `<text class="t" x="24" y="%g" font-size="14" fill="%s">Nothing public in the last three months.</text></svg>`, top+26, mutedColor)
		return b.String()
	}

	lineX := 32.0
	fmt.Fprintf(&b, `<line x1="%g" y1="%g" x2="%g" y2="%g" stroke="%s" stroke-width="2"/>`,
		lineX, top+activityRow/2, lineX, top+float64(len(items)-1)*activityRow+activityRow/2, border)

	for i, it := range items {
		y := top + float64(i)*activityRow + activityRow/2
		b.WriteString(`<g>`)

		var verb, tail, ic string
		switch it.Kind {
		case "release":
			verb, tail, ic = "Released", " "+it.Extra, "tag"
		case "created":
			verb, ic = "Created", "repo"
		default:
			ic = "repo-push"
			if it.Count == 1 {
				verb = "Pushed a commit to"
			} else {
				verb = fmt.Sprintf("Pushed %d commits to", it.Count)
			}
		}
		fmt.Fprintf(&b, `<circle cx="%g" cy="%g" r="15" fill="%s" stroke="%s"/>`, lineX, y, bgMuted, border)
		icon(&b, ic, lineX-8, y-8, 16, mutedColor)

		fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="14" fill="%s">%s <tspan font-weight="600" fill="%s">%s</tspan>%s</text>`,
			lineX+30, y+5, fgColor, esc(verb), accent, esc(it.Repo), esc(tail))
		fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="12" text-anchor="end" fill="%s">%s</text>`,
			activityW-20, y+4, mutedColor, it.At.Format("Jan 2"))
		b.WriteString(`</g>`)
	}
	b.WriteString(`</svg>`)
	return b.String()
}
