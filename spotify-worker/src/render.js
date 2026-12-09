// Draws the Spotify card, the same layout as the other profile cards (GitHub dark theme)

const font = `-apple-system, BlinkMacSystemFont, 'Segoe UI', 'Noto Sans', Helvetica, Arial, sans-serif`
const bg = '#0d1117'
const bgSubtle = '#151b23'
const bgMuted = '#212830'
const border = '#3d444d'
const fg = '#f0f6fc'
const muted = '#9198a1'
const green = '#1DB954'

const width = 840
const gap = 16
const half = (width - gap) / 2
const height = 200

// simple-icons.org (CC0)
const spotifyLogo = `<path d="M12 0C5.4 0 0 5.4 0 12s5.4 12 12 12 12-5.4 12-12S18.66 0 12 0zm5.521 17.34c-.24.359-.66.48-1.021.24-2.82-1.74-6.36-2.101-10.561-1.141-.418.122-.779-.179-.899-.539-.12-.421.18-.78.54-.9 4.56-1.021 8.52-.6 11.64 1.32.42.18.479.659.301 1.02zm1.44-3.3c-.301.42-.841.6-1.262.3-3.239-1.98-8.159-2.58-11.939-1.38-.479.12-1.02-.12-1.14-.6-.12-.48.12-1.021.6-1.141C9.6 9.9 15 10.561 18.72 12.84c.361.181.54.78.241 1.2zm.12-3.36C15.24 8.4 8.82 8.16 5.16 9.301c-.6.179-1.2-.181-1.38-.721-.18-.601.18-1.2.72-1.381 4.26-1.26 11.28-1.02 15.721 1.621.539.3.719 1.02.419 1.56-.299.421-1.02.599-1.559.3z"/>`

const esc = (s) => String(s ?? '').replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c])

function textWidth(s, size) {
  let w = 0
  for (const ch of s) {
    const code = ch.codePointAt(0)
    if (code > 0x2e80) w += 1
    else if ('mwMW'.includes(ch)) w += 0.85
    else if (ch !== ch.toLowerCase() && ch === ch.toUpperCase()) w += 0.66
    else if (/\d/.test(ch)) w += 0.56
    else if (" iljf.,'tr".includes(ch)) w += 0.32
    else w += 0.54
  }
  return w * size
}

function fit(s, max, size) {
  if (textWidth(s, size) <= max) return s
  const r = [...s]
  while (r.length > 1) {
    r.pop()
    const t = r.join('').trimEnd() + '…'
    if (textWidth(t, size) <= max) return t
  }
  return '…'
}

const clock = (ms) => {
  const s = Math.round(ms / 1000)
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
}

function fnv32a(s) {
  let h = 0x811c9dc5
  for (const b of new TextEncoder().encode(s)) {
    h ^= b
    h = Math.imul(h, 0x01000193) >>> 0
  }
  return h
}

const style = `<style>.t{font-family:${font}}
.eq rect{transform-box:fill-box;transform-origin:50% 100%;animation:eq 1s ease-in-out infinite alternate}
@keyframes eq{from{transform:scaleY(.25)}to{transform:scaleY(1)}}
@media (prefers-reduced-motion:reduce){.eq rect{animation:none}}</style>`

function card(w, h, title) {
  return `<rect x=".5" y=".5" width="${w - 1}" height="${h - 1}" rx="6" fill="${bg}" stroke="${border}"/>` +
    `<rect x="1" y="1" width="${w - 2}" height="44" rx="5" fill="${bgSubtle}"/>` +
    `<rect x="1" y="30" width="${w - 2}" height="15" fill="${bgSubtle}"/>` +
    `<line x1="1" y1="45.5" x2="${w - 1}" y2="45.5" stroke="${border}"/>` +
    `<text class="t" x="16" y="28" font-size="14" font-weight="600" fill="${fg}">${esc(title)}</text>`
}

function player(t) {
  const w = half, h = height, coverS = 122, top = 46
  const playing = !!t?.playing
  const title = playing ? 'Now playing' : 'Paused'
  let s = card(w, h, title)
  s += `<g transform="translate(${w - 32} 15) scale(${16 / 24})" fill="${green}">${spotifyLogo}</g>`
  if (playing) {
    const eqX = 16 + textWidth(title, 14) + 12
    s += '<g class="eq">'
    ;[0, 350, 150].forEach((d, i) => {
      s += `<rect x="${eqX + i * 5}" y="17" width="3" height="12" rx="1" fill="${green}" style="animation-delay:-${d}ms;animation-duration:${700 + d}ms"/>`
    })
    s += '</g>'
  }

  // cover
  const cx = 16, cy = top + 16
  s += `<defs><clipPath id="cover"><rect x="${cx}" y="${cy}" width="${coverS}" height="${coverS}" rx="6"/></clipPath></defs>`
  if (t?.cover) {
    s += `<image href="${t.cover}" x="${cx}" y="${cy}" width="${coverS}" height="${coverS}" clip-path="url(#cover)" preserveAspectRatio="xMidYMid slice"/>`
  } else {
    s += `<rect x="${cx}" y="${cy}" width="${coverS}" height="${coverS}" rx="6" fill="${bgMuted}"/>`
    s += `<g transform="translate(${cx + coverS / 2 - 24} ${cy + coverS / 2 - 24}) scale(2)" fill="${border}">${spotifyLogo}</g>`
  }
  s += `<rect x="${cx + 0.5}" y="${cy + 0.5}" width="${coverS - 1}" height="${coverS - 1}" rx="6" stroke="#fff" stroke-opacity=".08"/>`

  // text column, its bottom lines up with the cover
  const tx = cx + coverS + 16, tw = w - 16 - tx
  s += `<text class="t" x="${tx}" y="${cy + 16}" font-size="18" font-weight="600" fill="${fg}">${esc(fit(t?.name || 'Nothing played yet', tw, 18))}</text>`
  s += `<text class="t" x="${tx}" y="${cy + 38}" font-size="14" fill="${fg}">${esc(fit(t?.artist || '', tw, 14))}</text>`
  if (t?.album) s += `<text class="t" x="${tx}" y="${cy + 56}" font-size="12" fill="${muted}">${esc(fit(t.album, tw, 12))}</text>`

  // controls
  const mid = tx + tw / 2, ctrl = cy + coverS - 38
  s += `<g fill="${muted}"><path d="M${mid - 30} ${ctrl - 6}l-9 6 9 6zM${mid - 41} ${ctrl - 6}h2v12h-2z"/><path d="M${mid + 30} ${ctrl - 6}l9 6-9 6zM${mid + 39} ${ctrl - 6}h2v12h-2z"/></g>`
  s += `<circle cx="${mid}" cy="${ctrl}" r="15" fill="${fg}"/>`
  s += playing
    ? `<path d="M${mid - 5.5} ${ctrl - 5.5}h3.5v11h-3.5zM${mid + 2} ${ctrl - 5.5}h3.5v11h-3.5z" fill="${bg}"/>`
    : `<path d="M${mid - 3.5} ${ctrl - 6.5}l10 6.5-10 6.5z" fill="${bg}"/>`

  // progress
  const duration = t?.duration || 0
  let elapsed = t?.progress || 0
  if (!playing && duration > 0) {
    // nothing is playing, so the last track sits paused somewhere in the middle
    elapsed = duration * (0.25 + ((fnv32a((t.name || '') + (t.artist || '')) % 1000) / 1000) * 0.5)
  }
  elapsed = Math.min(elapsed, duration)
  const frac = duration > 0 ? elapsed / duration : 0
  const py = cy + coverS - 2, barX = tx + 36, barW = tw - 72
  s += `<rect x="${barX}" y="${py - 2}" width="${barW}" height="4" rx="2" fill="${bgMuted}"/>`
  s += `<text class="t" x="${tx + tw}" y="${py + 4}" font-size="11" text-anchor="end" fill="${muted}">${clock(duration)}</text>`

  const left = duration - elapsed
  if (!playing || left <= 0) {
    s += `<rect x="${barX}" y="${py - 2}" width="${(barW * frac).toFixed(1)}" height="4" rx="2" fill="${playing ? green : muted}"/>`
    s += `<circle cx="${(barX + barW * frac).toFixed(1)}" cy="${py}" r="5" fill="${fg}"/>`
    s += `<text class="t" x="${tx}" y="${py + 4}" font-size="11" fill="${muted}">${clock(elapsed)}</text>`
    return s
  }

  // playing: the bar and the knob run on from where the track is, at the track's own pace,
  // and stop at the end; the elapsed time ticks along with them
  const run = `${Math.round(left)}ms linear forwards`
  s += `<style>@keyframes fill{from{transform:scaleX(${frac.toFixed(4)})}to{transform:scaleX(1)}}
@keyframes knob{to{transform:translateX(${(barW * (1 - frac)).toFixed(1)}px)}}
.fill{transform-box:fill-box;transform-origin:0 50%;animation:fill ${run}}
.knob{animation:knob ${run}}
.sec{opacity:0;animation:sec 1s step-end}
.sec.last{animation-fill-mode:forwards}
@keyframes sec{from,to{opacity:1}}
@media (prefers-reduced-motion:reduce){.fill,.knob{animation:none}}</style>`
  s += `<rect class="fill" x="${barX}" y="${py - 2}" width="${barW}" height="4" rx="2" fill="${green}" style="transform:scaleX(${frac.toFixed(4)})"/>`
  s += `<circle class="knob" cx="${(barX + barW * frac).toFixed(1)}" cy="${py}" r="5" fill="${fg}"/>`

  // one label per second, each shown only during its own second
  const first = Math.floor(elapsed / 1000), last = Math.min(Math.floor(duration / 1000), first + 900)
  const offset = elapsed - first * 1000
  for (let sec = first; sec <= last; sec++) {
    const delay = Math.round((sec - first) * 1000 - offset) // the first label is already partway through its second
    const cls = sec === last ? 'sec last' : 'sec'
    s += `<text class="t ${cls}" x="${tx}" y="${py + 4}" font-size="11" fill="${muted}" style="animation-delay:${delay}ms">${clock(sec * 1000)}</text>`
  }
  return s
}

function topArtists(artists) {
  const w = half, h = height, top = 46
  let s = card(w, h, 'Top artists')
  s += `<text class="t" x="${w - 16}" y="28" font-size="12" text-anchor="end" fill="${muted}">this month</text>`
  s += '<defs><clipPath id="avatar"><circle cx="0" cy="0" r="11"/></clipPath></defs>'
  if (!artists?.length) {
    return s + `<text class="t" x="16" y="${top + 34}" font-size="14" fill="${muted}">Not enough listening yet.</text>`
  }
  const rowH = (h - top - 16) / 5
  artists.slice(0, 5).forEach((a, i) => {
    const y = top + 8 + rowH * (i + 0.5), ax = 46
    s += `<text class="t" x="16" y="${y + 4.5}" font-size="13" fill="${muted}">${i + 1}</text>`
    s += a.image
      ? `<g transform="translate(${ax} ${y})"><image href="${a.image}" x="-11" y="-11" width="22" height="22" clip-path="url(#avatar)" preserveAspectRatio="xMidYMid slice"/></g>`
      : `<circle cx="${ax}" cy="${y}" r="11" fill="${bgMuted}"/>`
    s += `<circle cx="${ax}" cy="${y}" r="10.5" stroke="#fff" stroke-opacity=".08"/>`
    s += `<text class="t" x="${ax + 22}" y="${y + 5}" font-size="14" fill="${fg}">${esc(fit(a.name, w - ax - 40, 14))}</text>`
  })
  return s
}

// render returns the whole card: the track on the left, top artists on the right
export function render(track, artists) {
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}" fill="none" role="img" aria-label="Listening on Spotify">` +
    `<title>Listening on Spotify</title>${style}` +
    `<svg x="0" y="0" width="${half}" height="${height}">${player(track)}</svg>` +
    `<svg x="${width - half}" y="0" width="${half}" height="${height}">${topArtists(artists)}</svg>` +
    '</svg>'
}
