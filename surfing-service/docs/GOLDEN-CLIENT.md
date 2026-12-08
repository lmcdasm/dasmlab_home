# Surfing — golden Personal CDN client (fast path)

Media bytes are on **Cloudflare R2 + CDN**. The browser must load/download from
absolute `https://pub-….r2.dev/...` URLs (or a future custom domain) — **not**
through `/api/surfing/serve` or the basement PVC.

## Current proof (2026-08-01)

| Check | Result |
|-------|--------|
| Manifest CDN URLs | 178/178 `https://` |
| Sample ~5.8 MB via CDN | ~0.31 s total |
| Same via `/serve` (PVC path) | ~0.46 s (slower; avoid) |
| FE `mediaUrl()` | passes through absolute URLs |
| FE download | uses CDN URL directly (no `?download=1` on R2) |

## Why it feels “fast fast”

1. Publish rewrote album URLs to R2 public base  
2. SPA links `<img>` / `<video>` / download straight at CF edge  
3. New publishes set `Cache-Control: public, max-age=31536000, immutable`

## Limits

- `*.r2.dev` is **rate-limited** (CF public development URL). For production
  speed/SLA, attach a custom domain on Cloudflare (`media.surfing.dasmlab.org`)
  once `dasmlab.org` is on CF.
- PVC remains staging for drafts; published gallery should never stream via OCP.

## Public-by-default uploads

Direct-to-R2 uploads still PUT a draft key first, then `POST …/complete`
promotes to `original/` and sets `published: true` when
`SURFING_AUTO_PUBLISH` is unset/true (default). Notes/download visibility
default to `public`. Set `SURFING_AUTO_PUBLISH=false` for draft-first +
manual Publish.

## Server scale-after (large video)

Videos upload to CDN first (browser may pre-scale mid-size clips; multi-GB
camera files skip browser encode). After complete, surfing-service queues
async **ffmpeg** for **every** video when `SURFING_AUTO_TRANSCODE=true`:
download → encode ≤1280p H.264 → upload `…/derived/{id}.mp4` → point gallery
at derived → **delete** `original/` (and draft) from R2. Download uses the
derived MP4. Startup backfills any clip still on `original/`/`draft/`.
Status: `transcode_status` = pending|running|done|failed. Manual:
`POST /days/:id/media/:mediaId/transcode`.

## Hard delete

`DELETE /days/:id/media/:mediaId` removes the manifest row and purges bytes:
PVC staging (if present), R2 draft key, R2 published/original key, and
`object_key` when set. Link-only rows (external URL, no file) drop from the
index only.

`POST …/unhide` remains for older soft-hidden rows; new deletes are permanent.

`ListDays` reloads the manifest from disk so multi-replica pods see deletes
written by siblings.

## Notes + kinds

| Field | Role |
|-------|------|
| `caption` | Short title on the card |
| `notes` | Longer session story |
| `kind` | `photo` \| `video` \| `other` (gallery section) |
| `external_url` | Open-out link (videos, Garmin, iPhone shares) |

- `PATCH /days/:id/media/:mediaId` — update notes/caption/kind/link  
- `POST /days/:id/media/link` — add link-only **More** items (no bytes)
- `POST /days/:id/theme/generate` — sample photos → AI banner/background on R2
  (`SURFING_AI_*`; OpenAI now, cheapcloud farm later)
- `POST /shares` + `GET /s/:token` — share tollgate (Copy CDN / social intents / unlock foreshadow)
- Videos map (interview-me style): plays, owner-approved **name tags** (text only), publish
- `POST …/media/:id/play` · `POST …/tags` · `POST …/tags/:tagId/approve|reject`

## Platform successor

`dasmlab-cdn-mgr` + mock-me **Content Management → Self-Serve Cloud Personal CDN**.

Value prop + share tollgate:
`docs/VALUE-PROP-PERSONAL-CDN.md`, `docs/SHARE-TOLLGATE.md`.
