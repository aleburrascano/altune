# Provider maximization

One markdown file per external provider, documenting **everything we can extract from it** —
not just what we currently wire. The goal: for each provider, know its full surface so we can
decide, deliberately, which capabilities to use and in what order.

## Why this folder exists

Discovery coverage and the owned-library product both live or die on how much we can pull from
each provider. Most providers expose far more than their official/public API advertises — the
internal JSON API their own website calls is usually richer, faster, and free. These docs capture
that surface, verified by **direct live probing** (per the project rule: check provider APIs
directly, don't answer from memory), so the knowledge compounds instead of being re-discovered
every session.

## The access doctrine (tiered)

When maximizing a provider, prefer access methods in this order:

1. **Internal JSON API** — the undocumented backend the provider's own website calls
   (e.g. `api-v2.soundcloud.com`, Deezer `gw-light.php`, Spotify's web-player API). Richest,
   fastest, and what the site itself trusts. Usually gated by a public key/token the site ships
   to every browser — bootstrap it, cache it, self-heal on rotation.
2. **Official / public API** — the sanctioned, documented endpoint (e.g. `api.deezer.com`,
   `itunes.apple.com/search`). Stable but often thinner, rate-limited, or partly paywalled.
3. **HTML scraping** — *last resort only*, when neither JSON API exists or both gate the data.
   The website is almost always rendered *from* the internal API, so scraping yields strictly
   **less** than tier 1. Fast scraping tooling exists, but reach for it only when there is no
   JSON backend to talk to.

> **Rule of thumb:** if a provider has an internal JSON API, scraping is the wrong tool. Find the
> API the site calls before writing a single CSS selector.

The doctrine generalizes across providers; the **key/token bootstrap is bespoke per provider**.

## ToS posture

Internal-API access is reverse-engineered and against most providers' ToS. Accepted for this
project's **self-hosted, personal/family use** — named explicitly, not hidden. Public-only reach:
truly private/unlisted content never surfaces.

## Per-provider status

| Provider | Doc | Audited | Notes |
|---|---|---|---|
| SoundCloud | — | ❌ removed 2026-12 | **Removed** with the old search (#4481): the new find asks YouTube Music only |
| Deezer | [deezer.md](deezer.md) | ✅ live-probed 2026-06-22 | **Lyrics only since #4481.** Synced + plain lyrics, writers and copyright via the anonymous-JWT `pipe.deezer.com` GraphQL: playback's lyrics reader → `GET /v1/playback/lyrics` → the player's lyrics sheet. The search, charts, content and enrichment uses went with the old search. The `pipe` lyrics path is reverse-engineered (grey, self-host, self-healing JWT) |
| iTunes / Apple Music | [itunes.md](itunes.md) | ✅ live-probed 2026-06-22 | **Store fill only since #4481.** The fill asks `/lookup` for an album's copyright by barcode and for an artist's songs (the "Appears on" candidates). Search, artwork and content went with the old search |
| YouTube Music | [youtube-music.md](youtube-music.md) | ✅ live-probed 2026-06-22 | **Search + artist content + keyless artist-artwork (cap 3) built.** The **widest catalog** (incl. the video/UGC long tail) + the **one keyless artist-image source iTunes lacks** — internal `youtubei/v1` (`WEB_REMIX` key, no quota), resizable hi-res photos via `YouTubeMusicArtworkResolver`. Everything else is **duplicative & deferred/skipped**: lyrics (Deezer owns, synced), monthly-listeners/subscribers popularity (Last.fm/Deezer), song-radio relatedness (needs `/feature-spec`, like SC/Last.fm), bio (Last.fm). Reverse-engineered internal API (grey, self-host); intermittent HTML-403 rate-limit — never call concurrently |
| MusicBrainz | [musicbrainz.md](musicbrainz.md) | ✅ live-probed 2026-06-22 / 06-21 | **Fully maximized.** Identity/consensus + `inc=` enrichment + CAA artwork; search-list artwork (cap 5) ✅ eval-passed (top-3 99.4%, ADR-0011); identity-merge (cap 4) removed, since only MusicBrainz search results fed it; Fanart.tv (cap 6) ✅ live-verified. Only the cold-entity background MBID-warm worker remains deferred. Not a live searcher: its 1 req/s limit cannot answer an all-kinds search inside the 1.5s deadline, so only `SearchStructured` (featured artists) queries its search endpoints |
| Last.fm | — | ❌ removed 2026-11 | **Removed.** Its API became paid on 2026-12-01; the adapter, enricher, consensus leg and `GET /discovery/enrichment/lastfm` are gone |
| Discogs | — | ❌ removed 2026-12 | **Removed** with the old search (#4481): its artwork fallback and identity consensus have no caller |

## How to audit a provider

Follow [`_template.md`](_template.md). Every claim about an endpoint or field must be backed by a
**live probe this session** (status code + real field dump), not recollection. Mark anything
unverified as `[INFERRED]`.
