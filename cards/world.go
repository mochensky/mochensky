package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	cellW   = 14.5
	cellH   = 14.5
	depthX  = 6.0
	depthY  = 13.0
	worldW  = 840.0
	textTop = 112.0
)

type rgb struct{ r, g, b float64 }

func hex(s string) rgb {
	var r, g, b int
	fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b)
	return rgb{float64(r), float64(g), float64(b)}
}

func (c rgb) shade(f float64) string {
	cl := func(v float64) int { return int(math.Max(0, math.Min(255, math.Round(v*f)))) }
	return fmt.Sprintf("#%02x%02x%02x", cl(c.r), cl(c.g), cl(c.b))
}

type material struct {
	top, side rgb
	strip     *rgb
	opacity   float64
	smooth    bool
}

var (
	grassTop = hex("#6aa84f")
	snowTop  = hex("#f4f8fb")
	mGrass   = material{top: grassTop, side: hex("#866043"), strip: &grassTop}
	mDirt    = material{top: hex("#866043"), side: hex("#866043")}
	mStone   = material{top: hex("#8f8f8f"), side: hex("#7d7d7d")}
	mSnow    = material{top: snowTop, side: hex("#7d7d7d"), strip: &snowTop}
	mDiamond = material{top: hex("#62e8de"), side: hex("#3cc7bd")}
	mSand    = material{top: hex("#e0d39a"), side: hex("#cdbf83")}
	mLog     = material{top: hex("#a5814f"), side: hex("#6b5130")}
	mLeaves  = material{top: hex("#3f8f2a"), side: hex("#357a23")}
	mWater   = material{top: hex("#3f76e4"), side: hex("#2f5fc4"), opacity: 0.9, smooth: true}
)

type column struct {
	blocks []material
	water  bool
	tree   bool
	height float64
}

func levelHeight(level string) int {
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

func hash(a, b int) int {
	h := uint32(a*73856093) ^ uint32(b*19349663)
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	return int(h % 1000)
}

func buildColumn(d day, w, best int) column {
	h := levelHeight(d.Level)
	if h == 0 {
		return column{water: true, height: 0.8}
	}
	if d.Count == best && best > 0 {
		h = 5
	}
	c := column{height: float64(h)}
	for z := 0; z < h; z++ {
		var m material
		switch {
		case z == h-1 && h == 5:
			m = mDiamond
		case z == h-1 && h == 4:
			m = mSnow
		case z == h-1 && h == 1 && hash(w, d.Week)%3 == 0:
			m = mSand
		case z == h-1:
			m = mGrass
		case z >= h-2:
			m = mDirt
		default:
			m = mStone
		}
		c.blocks = append(c.blocks, m)
	}
	if h <= 2 && c.blocks[h-1].strip == &grassTop && hash(d.Week, w)%9 == 0 {
		c.tree = true
	}
	return c
}

func drawWorld(cal *calendar) string {
	weeks := len(cal.Weeks)
	best, bestDate := 0, ""
	for _, wk := range cal.Weeks {
		for _, d := range wk {
			if d.Count > best {
				best, bestDate = d.Count, d.Date
			}
		}
	}

	cols := make([][]*column, weeks)
	for w, wk := range cal.Weeks {
		cols[w] = make([]*column, 7)
		for _, d := range wk {
			c := buildColumn(d, w, best)
			cols[w][d.Week] = &c
		}
	}
	heightAt := func(w, r int) float64 {
		if w < 0 || w >= weeks || r < 0 || r > 6 || cols[w][r] == nil {
			return -1
		}
		return cols[w][r].height
	}

	maxZ := 1.0
	for _, col := range cols {
		for _, c := range col {
			if c == nil {
				continue
			}
			z := c.height
			if c.tree {
				z += 2
			}
			maxZ = math.Max(maxZ, z)
		}
	}
	sceneW := float64(weeks)*cellW + 7*depthX
	ox := (worldW - sceneW) / 2
	oy := textTop + math.Max(0, maxZ*cellH+7*depthY-150) + 150
	height := oy + 16

	pt := func(x, r, z float64) string {
		return fmt.Sprintf("%.1f,%.1f", ox+x*cellW+r*depthX, oy-z*cellH-r*depthY)
	}
	poly := func(b *strings.Builder, fill string, opacity float64, smooth bool, pts ...string) {
		attr := ""
		if smooth {
			attr += ` class="n"`
		}
		if opacity > 0 && opacity < 1 {
			attr += fmt.Sprintf(` fill-opacity="%.2f"`, opacity)
		}
		fmt.Fprintf(b, `<polygon points="%s" fill="%s"%s/>`, strings.Join(pts, " "), fill, attr)
	}
	cube := func(b *strings.Builder, w, r int, z0, z1 float64, m material, cull bool) {
		fw, fr := float64(w), float64(r)
		front := !cull || heightAt(w, r-1) < z1
		right := !cull || heightAt(w+1, r) < z1
		if front {
			poly(b, m.side.shade(0.84), m.opacity, m.smooth, pt(fw, fr, z0), pt(fw+1, fr, z0), pt(fw+1, fr, z1), pt(fw, fr, z1))
			if m.strip != nil {
				zs := z1 - (z1-z0)*0.25
				poly(b, m.strip.shade(0.84), 0, false, pt(fw, fr, zs), pt(fw+1, fr, zs), pt(fw+1, fr, z1), pt(fw, fr, z1))
			}
		}
		if right {
			poly(b, m.side.shade(0.64), m.opacity, m.smooth, pt(fw+1, fr, z0), pt(fw+1, fr+1, z0), pt(fw+1, fr+1, z1), pt(fw+1, fr, z1))
			if m.strip != nil {
				zs := z1 - (z1-z0)*0.25
				poly(b, m.strip.shade(0.64), 0, false, pt(fw+1, fr, zs), pt(fw+1, fr+1, zs), pt(fw+1, fr+1, z1), pt(fw+1, fr, z1))
			}
		}
		light := 1.0
		if m.smooth {
			light = 0.97 + float64(hash(w, r)%7)*0.01
		}
		poly(b, m.top.shade(light), m.opacity, m.smooth, pt(fw, fr, z1), pt(fw+1, fr, z1), pt(fw+1, fr+1, z1), pt(fw, fr+1, z1))
	}

	var b strings.Builder
	svgOpen(&b, worldW, math.Ceil(height), "Contributions")
	b.WriteString(`<style>
polygon{stroke:#000;stroke-opacity:.14;stroke-width:.6;stroke-linejoin:round}
.n{stroke:none}
.t{font-family:` + fontFamily + `}
.w{animation:rise .6s cubic-bezier(.2,.8,.3,1) both}
@keyframes rise{from{opacity:0;transform:translateY(-18px)}to{opacity:1;transform:none}}
@media (prefers-reduced-motion:reduce){.w{animation:none}}
</style>`)

	for r := 6; r >= 0; r-- {
		for w := 0; w < weeks; w++ {
			c := cols[w][r]
			if c == nil {
				continue
			}
			fmt.Fprintf(&b, `<g class="w" style="animation-delay:%dms">`, w*22+(6-r)*30)
			if c.water {
				cube(&b, w, r, 0, c.height, mWater, true)
			}
			for z, m := range c.blocks {
				cube(&b, w, r, float64(z), float64(z+1), m, true)
			}
			if c.tree {
				top := float64(len(c.blocks))
				cube(&b, w, r, top, top+1, mLog, false)
				cube(&b, w, r, top+1, top+2, mLeaves, false)
			}
			b.WriteString(`</g>`)
		}
	}

	cur, longest := streaks(cal)
	fmt.Fprintf(&b, `<text class="t" x="24" y="34" font-size="18" font-weight="600" fill="%s">Contributions</text>`, accent)
	lines := []string{fmt.Sprintf("%d in the last year", cal.Total)}
	if bestDate != "" {
		t, _ := time.Parse("2006-01-02", bestDate)
		lines = append(lines, fmt.Sprintf("Best day: %s, %d contributions", t.Format("Jan 2"), best))
	}
	lines = append(lines, fmt.Sprintf("Current streak %s, longest %s", plural(cur, "day"), plural(longest, "day")))
	for i, l := range lines {
		fmt.Fprintf(&b, `<text class="t" x="24" y="%d" font-size="13" fill="%s">%s</text>`, 58+i*20, textColor, esc(l))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func streaks(cal *calendar) (current, longest int) {
	var days []day
	for _, wk := range cal.Weeks {
		days = append(days, wk...)
	}
	run := 0
	for _, d := range days {
		if d.Count > 0 {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	for i := len(days) - 1; i >= 0; i-- {
		if days[i].Count > 0 {
			current++
		} else if i != len(days)-1 {
			break
		}
	}
	return current, longest
}

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}
