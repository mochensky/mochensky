// Renders the Spotify card for the profile README on every request,
// so "Now playing" is current within seconds instead of the next Actions run.
import { render } from './render.js'

const TRACK_TTL = 15 // seconds the current track is reused, to stay far from Spotify's rate limits
const ARTISTS_TTL = 6 * 3600
const IMAGE_TTL = 7 * 24 * 3600

let token = { value: '', expires: 0 }

async function accessToken(env) {
  if (token.value && Date.now() < token.expires) return token.value
  const res = await fetch('https://accounts.spotify.com/api/token', {
    method: 'POST',
    headers: {
      Authorization: 'Basic ' + btoa(`${env.SPOTIFY_CLIENT_ID}:${env.SPOTIFY_CLIENT_SECRET}`),
      'Content-Type': 'application/x-www-form-urlencoded',
    },
    body: new URLSearchParams({ grant_type: 'refresh_token', refresh_token: env.SPOTIFY_REFRESH_TOKEN }),
  })
  if (!res.ok) throw new Error(`spotify token: ${res.status} ${await res.text()}`)
  const data = await res.json()
  token = { value: data.access_token, expires: Date.now() + (data.expires_in - 60) * 1000 }
  return token.value
}

// api calls the Web API and returns null when Spotify answers 204 No Content
async function api(env, path) {
  const res = await fetch('https://api.spotify.com/v1' + path, {
    headers: { Authorization: 'Bearer ' + (await accessToken(env)) },
  })
  if (res.status === 204) return null
  if (!res.ok) throw new Error(`spotify ${path}: ${res.status}`)
  return res.json()
}

// cached keeps a JSON value in the edge cache under a made-up URL
async function cached(key, ttl, load) {
  const cache = caches.default
  const req = new Request('https://cache.internal/' + encodeURIComponent(key))
  const hit = await cache.match(req)
  if (hit) return hit.json()
  const value = await load()
  await cache.put(req, new Response(JSON.stringify(value), { headers: { 'Cache-Control': `max-age=${ttl}` } }))
  return value
}

function base64(buf) {
  const bytes = new Uint8Array(buf)
  let s = ''
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  return btoa(s)
}

// dataURI inlines an image, since GitHub won't load external images inside an SVG
async function dataURI(url) {
  if (!url) return ''
  return cached('img:' + url, IMAGE_TTL, async () => {
    const res = await fetch(url)
    if (!res.ok) return ''
    const type = res.headers.get('content-type') || 'image/jpeg'
    if (!type.startsWith('image/')) return ''
    return `data:${type};base64,${base64(await res.arrayBuffer())}`
  })
}

// pickImage returns the smallest image that is still at least min pixels wide
function pickImage(images, min) {
  const ok = (images || []).filter((im) => im.width >= min).sort((a, b) => a.width - b.width)
  return ok[0]?.url || images?.[0]?.url || ''
}

async function toTrack(item) {
  return {
    name: item.name,
    artist: item.artists.map((a) => a.name).join(', '),
    album: item.album?.name || '',
    duration: item.duration_ms,
    cover: await dataURI(pickImage(item.album?.images, 300)),
  }
}

async function currentTrack(env) {
  const now = await api(env, '/me/player/currently-playing')
  if (now?.is_playing && now.item && now.currently_playing_type === 'track') {
    return { ...(await toTrack(now.item)), playing: true, progress: now.progress_ms }
  }
  const recent = await api(env, '/me/player/recently-played?limit=1')
  const last = recent?.items?.[0]?.track
  return last ? { ...(await toTrack(last)), playing: false } : null
}

function topArtists(env) {
  return cached('top-artists', ARTISTS_TTL, async () => {
    const top = await api(env, '/me/top/artists?time_range=short_term&limit=5')
    return Promise.all((top?.items || []).map(async (a) => ({ name: a.name, image: await dataURI(pickImage(a.images, 64)) })))
  })
}

const headers = {
  'Content-Type': 'image/svg+xml; charset=utf-8',
  // GitHub's image proxy honours this, so the README asks for a fresh card every time
  'Cache-Control': 'no-cache, no-store, must-revalidate, max-age=0',
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url)
    if (url.pathname === '/favicon.ico') return new Response(null, { status: 404 })

    try {
      const [now, artists] = await Promise.all([
        cached('track', TRACK_TTL, async () => ({ track: await currentTrack(env), at: Date.now() })),
        topArtists(env),
      ])
      // the track may come from the cache, so move its progress on by the time since it was fetched
      const track = now.track && { ...now.track }
      if (track?.playing) track.progress += Date.now() - now.at
      return new Response(render(track, artists), { headers })
    } catch (err) {
      console.error(err)
      return new Response(render(null, []), { headers })
    }
  },
}
