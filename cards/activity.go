package main

import (
	"fmt"
	"strings"
)

const (
	activityW   = 840.0
	activityRow = 34.0
)

func drawActivity(items []activityItem) string {
	top := 12.0
	height := top + float64(max(len(items), 1))*activityRow + 12

	var b strings.Builder
	svgOpen(&b, activityW, height, "Recent activity")
	b.WriteString(`<style>.t{font-family:` + fontFamily + `}
.r{animation:fade .5s ease-out both}
@keyframes fade{from{opacity:0;transform:translateX(-8px)}to{opacity:1;transform:none}}
@media (prefers-reduced-motion:reduce){.r{animation:none}}</style>`)

	if len(items) == 0 {
		fmt.Fprintf(&b, `<text class="t" x="24" y="%g" font-size="14" fill="%s">Nothing public in the last three months.</text></svg>`, top+20, textColor)
		return b.String()
	}

	lineX := 34.0
	fmt.Fprintf(&b, `<line x1="%g" y1="%g" x2="%g" y2="%g" stroke="%s" stroke-opacity=".35" stroke-width="2"/>`,
		lineX, top+activityRow/2, lineX, top+float64(len(items)-1)*activityRow+activityRow/2, textColor)

	for i, it := range items {
		y := top + float64(i)*activityRow + activityRow/2
		fmt.Fprintf(&b, `<g class="r" style="animation-delay:%dms">`, i*90)
		switch it.Kind {
		case "release":
			fmt.Fprintf(&b, `<rect x="%g" y="%g" width="11" height="11" transform="rotate(45 %g %g)" fill="#a371f7"/>`, lineX-5.5, y-5.5, lineX, y)
		case "created":
			fmt.Fprintf(&b, `<circle cx="%g" cy="%g" r="7" fill="%s"/><path d="M%g %gh8M%g %gv8" stroke="#fff" stroke-width="2"/>`, lineX, y, accent, lineX-4, y, lineX, y-4)
		default:
			fmt.Fprintf(&b, `<circle cx="%g" cy="%g" r="6" fill="#3fb950"/>`, lineX, y)
		}

		var verb, tail string
		switch it.Kind {
		case "release":
			verb, tail = "Released", " "+it.Extra
		case "created":
			verb = "Created"
		default:
			if it.Count == 1 {
				verb = "Pushed a commit to"
			} else {
				verb = fmt.Sprintf("Pushed %d commits to", it.Count)
			}
		}
		fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="14" dominant-baseline="central" fill="%s">%s <tspan font-weight="600" fill="%s">%s</tspan>%s</text>`,
			lineX+22, y, textColor, esc(verb), accent, esc(it.Repo), esc(tail))
		fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="13" text-anchor="end" dominant-baseline="central" fill="%s">%s</text>`,
			activityW-24, y, mutedColor, it.At.Format("Jan 2"))
		b.WriteString(`</g>`)
	}
	b.WriteString(`</svg>`)
	return b.String()
}
