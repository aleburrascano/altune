# Ubiquitous language

Shared vocabulary across code, tests, conversation, and documentation. When a term is used in the domain code under `services/go-api/internal/` or `client/src/`, it lives here with a precise meaning.

Reference: `[vault: wiki/concepts/Ubiquitous Language.md]`, `[vault: wiki/concepts/Domain-Driven Design.md]`.

This file stays **definitional** — what a term IS (shape, invariants, code location). Deep implementation rationale for discovery/provider concepts lives elsewhere and is fetched on demand — don't re-inflate entries with design narrative that belongs there. Provenance ("introduced by X") lives in the originating issue or ADR, not here.

## Rules

1. **One term, one meaning.** If "playlist" means two different things in two contexts, name them differently (e.g., `UserPlaylist` vs. `SmartPlaylist`).
2. **Code matches glossary.** Class names, method names, variable names use these terms verbatim. The `terminology-drift` hook flags drift.
3. **Glossary entries match code.** If a term appears here but not in the code, either delete it (premature) or build the type (overdue).
4. **Defined per bounded context** when a term diverges. Most terms are global; some need context-qualified entries (see "Per-context overrides" below).

## Adding a term

When `/feature-spec` or domain modeling introduces a new term:
1. Add it here in the same commit (the `terminology-drift` hook will flag if you don't).
2. Use the format below.
3. If the term overrides a global definition in a specific context, add a "Per-context overrides" entry.

## Format

```
- **TermName** — definition in 1–3 sentences. Cross-link to vault if applicable.
```

---

## Client to backend names

Each folder under `client/src/features/` carries the name of the backend module that owns its data. `scripts/check/feature-names.sh` runs in the check runner and fails when a feature folder is neither a module under `services/go-api/internal/` nor on its short device-only list. A new screen goes in the module that owns the data it shows, and never creates a new module.

| Client module | Backend module | What it owns |
| --- | --- | --- |
| `search` | `services/go-api/internal/search` | searching, search history, and the track, album and artist detail screens |
| `download` | `services/go-api/internal/download` | how a track's download progress and retry are tracked and shown |
| `library` | `services/go-api/internal/library` | the saved library and its playlists |
| `playback` | `services/go-api/internal/playback` | how the current track plays, the player screens, and the play queue |
| `offline` | device-only | which tracks are pinned for offline play on the device |
| `account` | auth (own module, #4103) | signing in, signing up, resetting a password, the account email and sign-out |
| `settings` | device-only | app preferences only |

---

## Glossary

### Canonical (terms with corresponding code)

- **Acquisition** — the bounded context that turns a saved Track into a playable audio file: search, select, download, verify, tag, store. A customer of **catalog**, not an aggregate owner. Code location: `services/go-api/internal/download/`.
- **Discovery** — the bounded context for finding music across providers: search, browse, enrichment and behavioural signals. It owns no saved tracks; it hands results to **catalog**. Defined in `services/go-api/internal/search/`.
- **Unreleased** — a track an artist has made but not released on streaming, found through Genius and shown on the artist page as a rail of cards; a card that groups several versions of one track opens a sheet listing them. Client code: `client/src/features/search/view/unreleased/`.
- **Event stream** — the per-user SSE feed of bus events served at `/v1/events`, with `Last-Event-ID` replay and a `resync` frame when the client cannot be caught up. Capped per user and globally. Defined in `services/go-api/internal/platform/eventstream/internal/adapters/handler/event_stream_handler.go`.
- **Track** — a single audio recording with metadata (title, artist, optional album/year/genre/track_number/album_artist/isrc/duration/artwork_url, `audio_ref`) plus an `AcquisitionStatus`. Aggregate root of the **catalog** bounded context; identity is `TrackId` (UUID); owned by a `UserId`. Defined in `services/go-api/internal/library/internal/domain/track.go`.
- **Playlist** — a user-created, named, ordered collection of tracks. Aggregate root of the **catalog** bounded context; identity is `PlaylistId` (UUID); owned by a `UserId`. Carries `name` (non-empty, ≤100 chars), timestamps, and an ordered tuple of `PlaylistTrack` entries — invariants: non-empty name, contiguous 0..N-1 positions, no duplicate track_ids. Defined in `services/go-api/internal/library/internal/domain/playlist.go`.
- **PlaylistTrack** — value object for a track's membership in a playlist: `track_id: TrackId` + `position: int` (0-indexed). Lives inside the Playlist aggregate, not standalone. Defined in `services/go-api/internal/library/internal/domain/playlist.go`.
- **AcquisitionStatus** — lifecycle of a saved track's audio acquisition: `pending` (not yet acquired), `ready` (acquired, streamable), `failed` (acquisition failed or file went missing; requires `failure_reason`). Wire-serialized lowercase. `audio_ref ↔ status` is a bidirectional invariant on Track: `audio_ref` set requires `ready`; `failed` requires `failure_reason` and clears `audio_ref`. Transitions are guarded and a disallowed one returns `ErrIllegalAcquisitionTransition` leaving the track unchanged: `MarkReady` from pending or failed, or from ready only under the same `audio_ref` (a different ref is refused); `ReplaceAudio` only from ready with audio; `MarkFailed` from pending or ready (audio went missing), not from failed; `FailAcquisition` (a failed acquisition attempt) only from pending; `RevertToPending` from ready or failed. Defined in `services/go-api/internal/library/internal/domain/track.go`.
- **FailureCode** — the stable, machine-readable code that prefixes a failed track's `failure_reason` (`no_match_found`, `source_unavailable`, `download_failed`, `storage_failed`, `acquisition_cancelled`, `acquisition_failed`, `ytdlp_error`, `acquisition_interrupted`), optionally followed by `: ` and a human-readable detail such as a candidate-rejection summary. The acquisition side emits it; `FailureMessage` derives the wire `failure_message` from the code alone. `source_unavailable` is the one code that is evidence about the source rather than the track — it was throttled, unreachable, or not installed — so it must never be read as the track not existing. Defined in `services/go-api/internal/library/internal/domain/failure.go`.
- **track IdempotencyKey** — optional client-minted token on `POST /v1/tracks` (the `Idempotency-Key` header), stable across retries of one logical save. Persisted on `Track` under a partial unique index `(user_id, idempotency_key)`; the create insert dedups on `ON CONFLICT DO NOTHING`, so two concurrent creates or a dropped-response retry sharing a key collapse to a single row (the key takes precedence over the content-derived dedup key). Nil when the client sends no key, falling back to content dedup. Mirrors the telemetry `event_id` pattern. Defined in `services/go-api/internal/library/internal/domain/track.go`; sent by `client/src/shared/apiClient/adapters/tracks.ts`.
- **ResultKind** — discriminator on `SearchResult`: `artist`, `album`, `track`, or `playlist`. Wire-serialized lowercase. Defined in `services/go-api/internal/search/internal/domain/enums.go`.
- **Confidence** — three-level enum on `SearchResult` for dedup-merge certainty: `high` (merged via an id-based `EntityResolutionTier` match — ISRC, UPC, MBID, or cross-provider bridge), `medium` (no id-based tier match, but merged from more than one source), `low` (standalone, unmerged result). Comparable: HIGH > MEDIUM > LOW. **Display-only since ADR-0007** — a client trust badge, not a ranking input; relevance (RRF fused with IDF-weighted token-similarity) drives order — there is no separate exact-match boost step. Defined in `services/go-api/internal/search/internal/domain/enums.go` (type); assigned in `services/go-api/internal/search/internal/service/merge.go`.
- **SourceRef** — one provider's reference to a merged `SearchResult`: `(provider, external_id, url)`. A multi-source result holds a tuple of these. Defined in `services/go-api/internal/search/internal/domain/search_result.go`.
- **SearchResult** — the merged, dedup'd discovery result on the wire: `(kind, title, subtitle?, image_url?, confidence, sources: tuple[SourceRef,...], extras)`. Invariants: non-empty title, non-empty sources. Defined in `services/go-api/internal/search/internal/domain/search_result.go`.
- **SearchQuery** — validated search input crossing into the use case: `(raw, query_norm, kinds: frozenset[ResultKind], limit)`. Invariants: non-empty `raw`, non-empty `kinds`, `1 ≤ limit ≤ 50`. Defined in `services/go-api/internal/search/internal/domain/search_query.go`.
- **ProviderStatus** — per-provider outcome of one scatter-gather call: `ok`, `timeout`, `error`, `rate_limited`, `circuit_open`. Surfaced on the wire's `providers[]` array. Defined in `services/go-api/internal/search/internal/domain/enums.go`.
- **CanonicalContentProvider** — the one provider (currently Deezer) whose ids back browseable content: album-track and artist-album lookups, featured-artist enrichment, the browseable-source ranking check, and the head of the artist-content fan-out. Tested via `IsCanonicalContentProvider`. Defined in `services/go-api/internal/search/internal/domain/enums.go`.
- **Favorite** — a user's saved marker on an artist, album or track, used to lift matching Discovery search results. Identity is `(user_id, kind, key)` where `key` is the normalized name derived by `FavoriteKey` — artists key on the name alone, albums and tracks on `artist|title`. Favoriting an artist also lifts that artist's albums and tracks. Not an entity in its own right: albums and artists have no rows, so a Favorite names them rather than pointing at them. Defined in `services/go-api/internal/search/internal/domain/favorite.go`.
- **SearchHistoryEntry** — per-user persisted search-history row. Identity `ID` (UUID); carries `(user_id, query, query_norm, executed_at, result_clicked_signature?)`. Defined in `services/go-api/internal/search/internal/domain/records.go`.
- **TrackAddedToLibrary** — the `track_added_to_library` event type published on a track's own generic `events.Event` envelope (`id`, `type`, `payload`, `timestamp`) when a track is freshly saved to a library; a dedup hit publishes none. `track_id` and the track's other fields ride in `payload`. Defined in `services/go-api/internal/shared/events/event_type.go`; published from `services/go-api/internal/library/service/add_track.go`.
- **InteractionTypeSearchPerformed** / **InteractionTypeResultClicked** — `InteractionType` values (wire names `search_performed`, `result_clicked`) on a discovery `InteractionEvent`, which carries `occurred_at`. Logged in v1. Defined in `services/go-api/internal/search/internal/domain/events.go`.
- **InteractionEvent** — the unified behavioral-telemetry envelope persisted to `search_events`: `(occurred_at, user_id, type, query_norm?, search_id?, payload)`. `EventType` is closed: `search_performed`, `results_shown`, `result_clicked`, `play`, `skip`, `completed`, `library_add`, `wrong_album`; new fields ride in JSONB `payload`. Defined in `services/go-api/internal/search/internal/domain/events.go`.
- **SearchId** — the UUID minted per `search_performed`, threaded onto every downstream engagement event so impression→click→play joins back to its search. Required by every show-conditioned metric (CTR@position, MRR/NDCG, counterfactual replay). Defined in `services/go-api/internal/search/internal/domain/events.go`.
- **ResultSignature** — the server-computed stable identity of a result, `(kind, normalized title, normalized subtitle)`, echoed on engagement events. The cross-query, cross-provider join key for attribution. Computed in `services/go-api/internal/search/internal/adapters/handler/discovery_handler.go`.
- **results_shown** — the visibility-confirmed impression event: emitted once per search when results actually enter the viewport, carrying the shown slate `(result_signature, position, provider, confidence)`. Prerequisite for position-bias correction; distinct from `search_performed`'s server-side "returned" snapshot.
- **SatisfactionConsumer** — the concrete `Name()` + `Signals(ctx, since)` behavioral-signal source, called directly (there is no `EventConsumer` port; a new signal is a new struct wired in by hand): `play`/`completed` (listen threshold 30s or 50% duration) ⇒ positive per-`result_signature` score; `skip` under 20s dwell ⇒ negative. Gated default-OFF by `BEHAVIORAL_RANKING_ENABLED`. Defined in `services/go-api/internal/search/internal/service/behavioral_signals.go`.
- **Exploration** — a small fraction (`EXPLORATION_RATE`, default 3%) of searches serve a randomized result order, stamped `exploration: true`. Generates unbiased propensity data for counterfactual eval. OFF by default (`EXPLORATION_ENABLED`). Defined in `services/go-api/internal/search/internal/service/query.go`.
- **session_id** — a rotating correlation id on every behavioral event's payload, grouping a search arc (search→click→play). Rotates on app foreground or 30 min idle. Client-managed in `client/src/shared/telemetry/eventSession.ts`.
- **abandoned_search** — a `search_performed` with no click, reformulated (same `session_id` fires another search within 60s). Defined in `PgxEventStore.AbandonedSearches` (`services/go-api/internal/search/internal/adapters/persistence/event_repo.go`) and exposed on `ports.EventQuery`.
- **event_id** / **two-tier reliability** — label-critical events (`library_add`, `wrong_album`) carry a client-minted idempotency key (`event_id`) via a client outbox; insert dedups on `ON CONFLICT DO NOTHING`. Everything else is fire-and-forget. Dual timestamps: `client_occurred_at` vs. `received_at`. Client outbox in `client/src/shared/telemetry/outbox.ts`.

- **Observe** — the operator-facing health, metrics, alert and live-tap surface of the backend: dependency health, live metrics, alert conditions with their notifiers, and the event and log taps that stream to admins. Bounded context in `services/go-api/internal/platform/monitoring/`.
- **Auth** — verifies bearer tokens, gates HTTP requests on them and carries the request user id and token-expiry context to other modules. Bounded context in `services/go-api/internal/platform/auth/`.

- **Artist** — a creator of tracks, surfaced as a `SearchResult` with `kind = ResultKind.ARTIST`, name in `title`, optional disambiguator (year/MBID) in `extras`.
- **Album** — a grouping of tracks released together, surfaced as a `SearchResult` with `kind = ResultKind.ALBUM`, title + artist subtitle + year in `extras`.
- **FeaturedArtist** — a guest/`feat.` credit on a track: immutable value object carrying `name`, optional `mbid`, optional `deezer_id`, `role` (only `featured` populated in v1). Not an entity — no lifecycle beyond membership on a `Track`. Grouping identity is `COALESCE(mbid, deezer_id, normalized name)`. Wire form in `SearchResult.Extras["featured_artists"]`; persisted in catalog via `featured_artists` + `track_featured_artists`. See ADR-0019. Defined in `services/go-api/internal/search/internal/domain/` (wire) and `services/go-api/internal/library/internal/domain/` (persisted).
- **FeaturedArtistResolver** — discovery service merging MusicBrainz `artist-credit[1..]` (name + MBID + joinphrase) with Deezer `/track/{id}` `contributors` (explicit `Featured` role + Deezer artist id) into an ordered `[]FeaturedArtist` — MB-primary, Deezer fills gaps. Used by the live search/detail path and by the catalog backfill (via port + bridge adapter), keyed on ISRC.
- **EntityResolutionTier** — how two results were identified as the same entity during dedup: `mbid`, `isrc`, `upc`, `bridge` (cross-provider id match via MB url-relations), or `none`. Identifier-based only — no text/duration similarity. Defined in `services/go-api/internal/search/internal/domain/enums.go`.

- **MBEnrichment** — immutable detail-screen enrichment from MusicBrainz: `mbid`, curated `genres`, `year`, `rating`+`rating_votes`, `primary_type`+`secondary_types` (album only), `external_ids`, HD `artwork_url`. Not persisted — live read on detail-open. Defined in `services/go-api/internal/search/internal/domain/`.
- **MetadataEnricher** — outbound port: `(ResultKind, MBID) → MBEnrichment`. Implemented by the MusicBrainz adapter. Defined in `services/go-api/internal/search/internal/ports/ports.go`.
- **EnrichmentCache** — outbound port: read-through cache of `MBEnrichment` keyed by `(kind, mbid)` or negative-cached `(kind, normalized title+subtitle)`. Redis-backed, no-op when absent. Defined in `services/go-api/internal/search/internal/ports/ports.go`.
- **external_ids** — field on `MBEnrichment`: lowercase provider name → bare id (`deezer`, `spotify`, `discogs`, `wikidata`), from MB url-relations. Display-only in v1, not yet a merge input.

- **EntityIdentity** — durable cross-provider identity record: `(provider, external_id, kind) → (mbid, xref)`. Keyed on stable provider ids, never names. Held in the `entity_identity` table, which is frozen: its only writer was the search-time identity stamper, gone since MusicBrainz left search, so the rows are only read now, by artist detail and by search's artwork filler.
- **IdentityStore** — read-only outbound port over `EntityIdentity`: `LookupByProviderID(kind, provider, external_id)`. Postgres source of truth, Redis read-through on the hot path. Defined in `services/go-api/internal/search/internal/ports/ports.go`.

- **DiscogsArtistInfo** — artist enrichment resolved from Discogs: `(id, name, genre, country, overlap)`, `overlap` scoring how many of the artist's known albums a candidate Discogs artist's releases share. Not persisted. Defined in `services/go-api/internal/search/internal/ports/ports.go`; resolved by `DiscogsAdapter.ResolveDiscogsArtist` in `services/go-api/internal/search/internal/adapters/discogs/discogs.go`.
- **DiscogsRelease** — one release from a Discogs artist's discography, `(title, year, type)`, used for the artist-overlap match above. Defined in `services/go-api/internal/search/internal/ports/ports.go`.


- **DeezerLyrics** — immutable Deezer-sourced lyrics for a track: `plain`, `synced_lines` (LRC-style), `writers`, `copyright`. Not persisted. The one metadata axis no other audited provider carries. Track-only. Defined in `services/go-api/internal/search/internal/domain/enrichment.go`.
- **LyricsProvider** — outbound port: `ResolveTrackID(artist, title) → Lookup(trackID) → DeezerLyrics` via Deezer's internal GraphQL. "No lyrics" returns empty value + nil error (negative-cacheable). Defined in `services/go-api/internal/search/internal/ports/ports.go`.
- **LyricsCache** — outbound port: read-through cache of `DeezerLyrics` keyed by normalized `(artist, title)`. Long TTL positive, short TTL negative. Redis-backed, no-op when absent. Defined in `services/go-api/internal/search/internal/ports/ports.go`.

- **Queue** — the runtime playback sequence: ordered tracks, current index, shuffle state, repeat mode. Created on play-from-playlist/library/search. Client-managed; server persists a snapshot for resume-on-reopen. Defined in `client/src/features/playback/core/queueStore.ts`.
- **Playback** — the bounded context that persists a user's Queue snapshot for resume-on-reopen and enriches its current track. Code in services/go-api/internal/playback/.
- **QueuePosition** — a position-only save of the persisted queue snapshot: `(CurrentIdx, CurrentTrackId, PositionMs)`, no track lists. Applies only when the stored queue holds `CurrentTrackId` at `CurrentIdx`; ordered against full saves by the same stale-write guard. Sent via `PUT /v1/playback/queue-state/position`. Defined in `services/go-api/internal/playback/internal/domain/queue_position.go`.
- **RepeatMode** — three-state enum: `off` (stop at end), `all` (loop queue), `one` (loop current track). Defined in `client/src/features/playback/core/queueState.ts`.
- **Detail** — the client screen for one artist, album or track: its header, tracks or albums, and the MusicBrainz and lyrics enrichments read live on open. Code in `client/src/features/search/` (the detail screens).
- **Settings** — the client screen for a user's preferences (appearance, library, offline downloads) and sign-out. Code in `client/src/features/settings/`.
- **Player** — the client feature that plays the current track, through react-native-track-player on native and the browser's audio on the web, and draws the mini player, full player, lyrics and queue screens. Code in `client/src/features/playback/`.
- **SignIn** — the client screens for signing in, signing up, resetting a password and returning from an email link, and the gate that keeps a signed-out user on them. Code in `client/src/features/account/`.
- **Offline** — playback with no network, from tracks the user pinned and the app downloaded to the device. Native only; web has no offline downloads. Code in `client/src/features/offline/`.


### Future (illustrative — to be added when the spec that introduces them ships)

- **Library** — a user's personal collection. Each user has exactly one library. The library references tracks from the catalog; it does not own them.
- **Play** — the event of a track being listened to (registered at threshold, e.g., 30s or 50% of duration).
- **Favorite** — a user-applied boolean marker on a track within their library.

---

## Per-context overrides

When the same term means different things in different contexts, define each:

```
- **TermName** (in <Context>) — context-specific meaning.
```

_(empty — populated when context divergence happens)_

---

## Anti-patterns

- **Synonyms drift** — "song" and "track" used interchangeably. Pick one; ban the other.
- **Implementation leakage** — "TrackRow" or "TrackDTO" in glossary. Those are infrastructure, not domain.
- **Vague entries** — "User: a person who uses the app." Useless. If a term is in the glossary, it earns its place with a precise definition.
- **Stale entries** — terms that were once in the code but were renamed/removed. Delete or mark deprecated.

## Banned terms

Terms that **must not** appear in altune code (caught by the `terminology-drift` hook and by code review):

- **Song** — synonym of `Track`. The legacy `music-manager` used "song" as its primary noun (`songs` table, `Song` class). altune uses `Track` exclusively. Appears only as source-data naming during the legacy-library import — never as a type or column in altune.

## Structural words

Words a folder name may use without a glossary term; each names a part of a screen or an outside technology, never a domain concept.

- `screen`, `http`, `platform`, `wire`, `api`, `client`, `ui`, `files`, `device`, `lifecycle`, `navigation`, `telemetry`, `hero`, `timing`, `math`, `concurrency`
