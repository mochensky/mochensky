package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const spotifyScopes = "user-read-currently-playing user-read-recently-played user-top-read"

type track struct {
	Name, Artist, Album string
	Cover               string // data URI, empty when there is no art
	NowPlaying          bool
	At                  time.Time
	Progress, Duration  time.Duration
}

type topArtist struct {
	Name  string
	Image string // data URI
}

type listening struct {
	Last    track
	Artists []topArtist
}

type spotify struct {
	clientID, clientSecret, refreshToken string
	access                               string
}

func (s *spotify) token(form url.Values) (map[string]any, error) {
	req, err := http.NewRequest("POST", "https://accounts.spotify.com/api/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(s.clientID, s.clientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var res map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("spotify token: %s %v", resp.Status, res["error_description"])
	}
	return res, nil
}

func (s *spotify) login() error {
	res, err := s.token(url.Values{"grant_type": {"refresh_token"}, "refresh_token": {s.refreshToken}})
	if err != nil {
		return err
	}
	s.access, _ = res["access_token"].(string)
	return nil
}

// get calls the Web API; ok is false when Spotify answers 204 No Content
func (s *spotify) get(path string, out any) (ok bool, err error) {
	req, err := http.NewRequest("GET", "https://api.spotify.com/v1"+path, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "Bearer "+s.access)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNoContent {
		return false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("spotify %s: %s", path, resp.Status)
	}
	return true, json.NewDecoder(resp.Body).Decode(out)
}

type spotifyImage struct {
	URL   string `json:"url"`
	Width int    `json:"width"`
}

type spotifyTrack struct {
	Name     string `json:"name"`
	Duration int    `json:"duration_ms"`
	Artists  []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Album struct {
		Name   string         `json:"name"`
		Images []spotifyImage `json:"images"`
	} `json:"album"`
}

// pickImage returns the smallest image that is still at least min pixels wide
func pickImage(images []spotifyImage, min int) string {
	best := ""
	bestW := 0
	for _, im := range images {
		if im.Width >= min && (best == "" || im.Width < bestW) {
			best, bestW = im.URL, im.Width
		}
	}
	if best == "" && len(images) > 0 {
		best = images[0].URL
	}
	return best
}

func (t spotifyTrack) toTrack() track {
	var names []string
	for _, a := range t.Artists {
		names = append(names, a.Name)
	}
	out := track{Name: t.Name, Artist: strings.Join(names, ", "), Album: t.Album.Name, Duration: time.Duration(t.Duration) * time.Millisecond}
	if u := pickImage(t.Album.Images, 300); u != "" {
		out.Cover, _ = dataURI(u)
	}
	return out
}

func (s *spotify) listening() (*listening, error) {
	if err := s.login(); err != nil {
		return nil, err
	}
	res := &listening{}

	var now struct {
		Playing  bool          `json:"is_playing"`
		Progress int           `json:"progress_ms"`
		Type     string        `json:"currently_playing_type"`
		Item     *spotifyTrack `json:"item"`
	}
	ok, err := s.get("/me/player/currently-playing", &now)
	if err != nil {
		return nil, err
	}
	if ok && now.Playing && now.Item != nil && now.Type == "track" {
		res.Last = now.Item.toTrack()
		res.Last.NowPlaying = true
		res.Last.Progress = time.Duration(now.Progress) * time.Millisecond
	} else {
		var recent struct {
			Items []struct {
				Track    spotifyTrack `json:"track"`
				PlayedAt time.Time    `json:"played_at"`
			} `json:"items"`
		}
		if _, err := s.get("/me/player/recently-played?limit=1", &recent); err != nil {
			return nil, err
		}
		if len(recent.Items) > 0 {
			res.Last = recent.Items[0].Track.toTrack()
			res.Last.At = recent.Items[0].PlayedAt
		}
	}

	var top struct {
		Items []struct {
			Name   string         `json:"name"`
			Images []spotifyImage `json:"images"`
		} `json:"items"`
	}
	if _, err := s.get("/me/top/artists?time_range=short_term&limit=5", &top); err != nil {
		return nil, err
	}
	for _, a := range top.Items {
		ta := topArtist{Name: a.Name}
		if u := pickImage(a.Images, 64); u != "" {
			ta.Image, _ = dataURI(u)
		}
		res.Artists = append(res.Artists, ta)
	}
	return res, nil
}

// dataURI downloads an image and inlines it, since GitHub won't load external images inside an SVG
func dataURI(u string) (string, error) {
	resp, err := http.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("image: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return "", err
	}
	mime := http.DetectContentType(data)
	if !strings.HasPrefix(mime, "image/") {
		return "", fmt.Errorf("image: unexpected %s", mime)
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func clock(d time.Duration) string {
	s := int(d.Round(time.Second).Seconds())
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

const playerH = 200.0

// drawListening renders two cards side by side, like the stats row:
// the current (or paused) track on the left, top artists on the right
func drawListening(l *listening) string {
	var b strings.Builder
	svgOpen(&b, contribW, playerH, "Listening on Spotify")
	fmt.Fprintf(&b, `<svg x="0" y="0" width="%g" height="%g">%s</svg>`, smallW, playerH, inner(drawPlayer(l.Last)))
	fmt.Fprintf(&b, `<svg x="%g" y="0" width="%g" height="%g">%s</svg>`, contribW-smallW, smallW, playerH, inner(drawTopArtists(l.Artists)))
	b.WriteString(`</svg>`)
	return b.String()
}

func drawPlayer(t track) string {
	const w, h, coverS = smallW, playerH, 122.0
	green := brands["spotify"].color

	var b strings.Builder
	svgOpen(&b, w, h, "Spotify")
	b.WriteString(`<style>` + baseStyle + `
.eq rect{transform-box:fill-box;transform-origin:50% 100%;animation:eq 1s ease-in-out infinite alternate}
@keyframes eq{from{transform:scaleY(.25)}to{transform:scaleY(1)}}
@media (prefers-reduced-motion:reduce){.eq rect{animation:none}}</style>`)
	card(&b, w, h)
	title := "Paused"
	if t.NowPlaying {
		title = "Now playing"
	}
	top := cardHeader(&b, w, title)
	fmt.Fprintf(&b, `<g transform="translate(%g 15) scale(%g)" fill="%s">%s</g>`, w-32, 16.0/24, green, brands["spotify"].path)
	if t.NowPlaying {
		eqX := 16 + textWidth(title, 14) + 12
		b.WriteString(`<g class="eq">`)
		for i, d := range []int{0, 350, 150} {
			fmt.Fprintf(&b, `<rect x="%g" y="17" width="3" height="12" rx="1" fill="%s" style="animation-delay:-%dms;animation-duration:%dms"/>`, eqX+float64(i)*5, green, d, 700+d)
		}
		b.WriteString(`</g>`)
	}

	// cover
	cx, cy := 16.0, top+16
	fmt.Fprintf(&b, `<defs><clipPath id="cover"><rect x="%g" y="%g" width="%g" height="%g" rx="6"/></clipPath></defs>`, cx, cy, coverS, coverS)
	if t.Cover != "" {
		fmt.Fprintf(&b, `<image href="%s" x="%g" y="%g" width="%g" height="%g" clip-path="url(#cover)" preserveAspectRatio="xMidYMid slice"/>`, t.Cover, cx, cy, coverS, coverS)
	} else {
		fmt.Fprintf(&b, `<rect x="%g" y="%g" width="%g" height="%g" rx="6" fill="%s"/>`, cx, cy, coverS, coverS, bgMuted)
		fmt.Fprintf(&b, `<g transform="translate(%g %g) scale(2)" fill="%s">%s</g>`, cx+coverS/2-24, cy+coverS/2-24, border, brands["spotify"].path)
	}
	fmt.Fprintf(&b, `<rect x="%g" y="%g" width="%g" height="%g" rx="6" stroke="#fff" stroke-opacity=".08"/>`, cx+.5, cy+.5, coverS-1, coverS-1)

	// text column, its bottom lines up with the cover
	tx := cx + coverS + 16
	tw := w - 16 - tx
	name := t.Name
	if name == "" {
		name = "Nothing played yet"
	}
	fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="18" font-weight="600" fill="%s">%s</text>`, tx, cy+16, fgColor, esc(fit(name, tw, 18)))
	fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="14" fill="%s">%s</text>`, tx, cy+38, fgColor, esc(fit(t.Artist, tw, 14)))
	if t.Album != "" {
		fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="12" fill="%s">%s</text>`, tx, cy+56, mutedColor, esc(fit(t.Album, tw, 12)))
	}

	// controls
	mid := tx + tw/2
	ctrl := cy + coverS - 38
	fmt.Fprintf(&b, `<g fill="%s"><path d="M%g %gl-9 6 9 6zM%g %gh2v12h-2z"/><path d="M%g %gl9 6-9 6zM%g %gh2v12h-2z"/></g>`,
		mutedColor, mid-30, ctrl-6, mid-41, ctrl-6, mid+30, ctrl-6, mid+39, ctrl-6)
	fmt.Fprintf(&b, `<circle cx="%g" cy="%g" r="15" fill="%s"/>`, mid, ctrl, fgColor)
	if t.NowPlaying {
		fmt.Fprintf(&b, `<path d="M%g %gh3.5v11h-3.5zM%g %gh3.5v11h-3.5z" fill="%s"/>`, mid-5.5, ctrl-5.5, mid+2, ctrl-5.5, bgColor)
	} else {
		fmt.Fprintf(&b, `<path d="M%g %gl10 6.5-10 6.5z" fill="%s"/>`, mid-3.5, ctrl-6.5, bgColor)
	}

	// progress, a snapshot of where the track was
	elapsed := t.Progress
	if !t.NowPlaying && t.Duration > 0 {
		// nothing is playing, so the last track sits paused somewhere in the middle
		hs := fnv.New32a()
		hs.Write([]byte(t.Name + t.Artist))
		elapsed = time.Duration(float64(t.Duration) * (0.25 + float64(hs.Sum32()%1000)/1000*0.5))
	}
	py := cy + coverS - 2
	barX, barW := tx+36, tw-72
	fill := mutedColor
	if t.NowPlaying {
		fill = green
	}
	frac := 0.0
	if t.Duration > 0 {
		frac = math.Min(1, float64(elapsed)/float64(t.Duration))
	}
	fmt.Fprintf(&b, `<rect x="%g" y="%g" width="%g" height="4" rx="2" fill="%s"/>`, barX, py-2, barW, bgMuted)
	fmt.Fprintf(&b, `<rect x="%g" y="%g" width="%.1f" height="4" rx="2" fill="%s"/>`, barX, py-2, barW*frac, fill)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%g" r="5" fill="%s"/>`, barX+barW*frac, py, fgColor)
	fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="11" fill="%s">%s</text>`, tx, py+4, mutedColor, clock(elapsed))
	fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="11" text-anchor="end" fill="%s">%s</text>`, tx+tw, py+4, mutedColor, clock(t.Duration))

	b.WriteString(`</svg>`)
	return b.String()
}

func drawTopArtists(artists []topArtist) string {
	const w, h = smallW, playerH
	var b strings.Builder
	svgOpen(&b, w, h, "Top artists")
	b.WriteString(`<style>` + baseStyle + `</style>`)
	card(&b, w, h)
	top := cardHeader(&b, w, "Top artists")
	fmt.Fprintf(&b, `<text class="t" x="%g" y="28" font-size="12" text-anchor="end" fill="%s">this month</text>`, w-16, mutedColor)
	b.WriteString(`<defs><clipPath id="avatar"><circle cx="0" cy="0" r="11"/></clipPath></defs>`)

	if len(artists) == 0 {
		fmt.Fprintf(&b, `<text class="t" x="16" y="%g" font-size="14" fill="%s">Not enough listening yet.</text></svg>`, top+34, mutedColor)
		return b.String()
	}
	rowH := (h - top - 16) / 5
	for i, a := range artists {
		y := top + 8 + rowH*(float64(i)+.5)
		fmt.Fprintf(&b, `<text class="t" x="16" y="%g" font-size="13" fill="%s">%d</text>`, y+4.5, mutedColor, i+1)
		ax := 46.0
		if a.Image != "" {
			fmt.Fprintf(&b, `<g transform="translate(%g %g)"><image href="%s" x="-11" y="-11" width="22" height="22" clip-path="url(#avatar)" preserveAspectRatio="xMidYMid slice"/></g>`, ax, y, a.Image)
		} else {
			fmt.Fprintf(&b, `<circle cx="%g" cy="%g" r="11" fill="%s"/>`, ax, y, bgMuted)
		}
		fmt.Fprintf(&b, `<circle cx="%g" cy="%g" r="10.5" stroke="#fff" stroke-opacity=".08"/>`, ax, y)
		fmt.Fprintf(&b, `<text class="t" x="%g" y="%g" font-size="14" fill="%s">%s</text>`, ax+22, y+5, fgColor, esc(fit(a.Name, w-ax-40, 14)))
	}
	b.WriteString(`</svg>`)
	return b.String()
}
