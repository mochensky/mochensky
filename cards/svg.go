package main

import (
	"fmt"
	"strings"
	"unicode"
)

const (
	fontFamily = `'Segoe UI', Ubuntu, 'Helvetica Neue', Sans-Serif`
	accent     = "#00ADD8"
	textColor  = "#8b949e"
	mutedColor = "#6e7681"
)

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
		case unicode.IsUpper(r) || r == 'm' || r == 'w':
			w += 0.68
		case r == ' ' || r == 'i' || r == 'l' || r == 'j' || r == '.' || r == ',' || r == '\'':
			w += 0.3
		default:
			w += 0.55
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
	fmt.Fprintf(b, `<svg xmlns="http://www.w3.org/2000/svg" width="%g" height="%g" viewBox="0 0 %g %g" role="img" aria-label="%s">`, w, h, w, h, esc(title))
	fmt.Fprintf(b, `<title>%s</title>`, esc(title))
}
