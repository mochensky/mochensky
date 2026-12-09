package main

import (
	"fmt"
	"math"
	"strings"
)

const badgeH = 32.0

// drawBadge renders a social link as a GitHub-style button
func drawBadge(key string) string {
	br := brands[key]
	textW := math.Ceil(textWidth(br.name, 14) * 1.04)
	w := 12 + 16 + 8 + textW + 14

	var b strings.Builder
	svgOpen(&b, w, badgeH, br.name)
	b.WriteString(`<style>.t{font-family:` + fontFamily + `}</style>`)
	fmt.Fprintf(&b, `<rect x=".5" y=".5" width="%g" height="%g" rx="6" fill="%s" stroke="%s"/>`, w-1, badgeH-1, bgMuted, border)
	fmt.Fprintf(&b, `<g transform="translate(12 8) scale(%g)" fill="%s">%s</g>`, 16.0/24, br.color, br.path)
	fmt.Fprintf(&b, `<text class="t" x="%g" y="21" font-size="14" font-weight="500" text-anchor="middle" fill="%s">%s</text>`, 36+textW/2, fgColor, esc(br.name))
	b.WriteString(`</svg>`)
	return b.String()
}

type stackIcon struct {
	key, name string
	viewBox   string // of the logo
	logo      string // the logo's markup, in its own colors
}

// drawStackIcon puts a tool's logo on a tile in the same style as the cards
func drawStackIcon(ic stackIcon) string {
	const tile, logo = 256.0, 140.0
	var b strings.Builder
	svgOpen(&b, tile, tile, ic.name)
	fmt.Fprintf(&b, `<rect x="4" y="4" width="248" height="248" rx="56" fill="%s" stroke="%s" stroke-width="6"/>`, bgSubtle, border)
	off := (tile - logo) / 2
	fmt.Fprintf(&b, `<svg x="%g" y="%g" width="%g" height="%g" viewBox="%s">%s</svg>`, off, off, logo, logo, ic.viewBox, ic.logo)
	b.WriteString(`</svg>`)
	return b.String()
}
