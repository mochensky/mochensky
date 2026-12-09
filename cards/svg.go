package main

import (
	"fmt"
	"strings"
	"unicode"
)

// GitHub dark theme colors
const (
	fontFamily = `-apple-system, BlinkMacSystemFont, 'Segoe UI', 'Noto Sans', Helvetica, Arial, sans-serif`
	bgColor    = "#0d1117"
	bgSubtle   = "#151b23"
	bgMuted    = "#212830"
	border     = "#3d444d"
	fgColor    = "#f0f6fc"
	mutedColor = "#9198a1"
	accent     = "#4493f8"
)

// contribution levels, empty to busiest
var levels = []string{"#151b23", "#033a16", "#196c2e", "#2ea043", "#56d364"}

// the same levels one step brighter, used by the wave
var glow = []string{"#0f3a1d", "#1b5e2d", "#2ea043", "#56d364", "#7ee787"}

const baseStyle = `.t{font-family:` + fontFamily + `}`

func esc(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func textWidth(s string, size float64) float64 {
	w := 0.0
	for _, r := range s {
		switch {
		case r > 0x2E80:
			w += 1.0
		case r == 'm' || r == 'w' || r == 'M' || r == 'W':
			w += 0.85
		case unicode.IsUpper(r):
			w += 0.66
		case unicode.IsDigit(r):
			w += 0.56
		case r == ' ' || r == 'i' || r == 'l' || r == 'j' || r == '.' || r == ',' || r == '\'' || r == 't' || r == 'f' || r == 'r':
			w += 0.32
		default:
			w += 0.54
		}
	}
	return w * size
}

func fit(s string, max, size float64) string {
	if textWidth(s, size) <= max {
		return s
	}
	r := []rune(s)
	for len(r) > 1 {
		r = r[:len(r)-1]
		t := strings.TrimRight(string(r), " ") + "…"
		if textWidth(t, size) <= max {
			return t
		}
	}
	return "…"
}

func svgOpen(b *strings.Builder, w, h float64, title string) {
	fmt.Fprintf(b, `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="%g" height="%g" viewBox="0 0 %g %g" fill="none" role="img" aria-label="%s">`, w, h, w, h, esc(title))
	fmt.Fprintf(b, `<title>%s</title>`, esc(title))
}

// card draws the bordered box every card sits in
func card(b *strings.Builder, w, h float64) {
	fmt.Fprintf(b, `<rect x=".5" y=".5" width="%g" height="%g" rx="6" fill="%s" stroke="%s"/>`, w-1, h-1, bgColor, border)
}

// cardHeader draws a title row with a divider under it, like a GitHub Box-header
func cardHeader(b *strings.Builder, w float64, title string) float64 {
	fmt.Fprintf(b, `<rect x="1" y="1" width="%g" height="44" rx="5" fill="%s"/>`, w-2, bgSubtle)
	fmt.Fprintf(b, `<rect x="1" y="30" width="%g" height="15" fill="%s"/>`, w-2, bgSubtle)
	fmt.Fprintf(b, `<line x1="1" y1="45.5" x2="%g" y2="45.5" stroke="%s"/>`, w-1, border)
	fmt.Fprintf(b, `<text class="t" x="16" y="28" font-size="14" font-weight="600" fill="%s">%s</text>`, fgColor, esc(title))
	return 46
}

// icon places a 16x16 octicon at x, y scaled to size
func icon(b *strings.Builder, name string, x, y, size float64, color string) {
	fmt.Fprintf(b, `<g transform="translate(%g %g) scale(%g)" fill="%s">%s</g>`, x, y, size/16, color, octicons[name])
}
