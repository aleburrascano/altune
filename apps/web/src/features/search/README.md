`search` owns how a query becomes the suggestions, history and sectioned results a person sees, and what the track, album and artist pages show and let them do: favourite, save to the library, retry a failed download, and ask the player to play.

The web port of `apps/expo/src/features/search`. The query lives in the URL (`/search?q=`), so back, reload and a shared link keep it. A detail page is `/track|album|artist/:provider/:externalId?q=<title and artist>`: the page finds its result again with one search of that `q`, kind-filtered, and picks the hit whose source matches the ids in the path. `SearchProvider` hands the screens their ports; `src/web` builds them.

The "Add to playlist" button on a library track opens the sheet that `SearchProvider` receives as its `playlistSheet` prop; `src/web` supplies the `library` one, because a feature never imports another.

## Look

The screens are drawn with the shared vocabulary in `src/styles.css` (`.btn`, `.segments`, `.pill`, `.art`, `.detail`, `.facts`, `.cards`, `.rail-row`, `.section`, `.notice`, `.empty`, `.dialog`) plus the last section of that file, which holds only what these screens add (`sx-` and `hit` classes: the start page hero, result rows and cards, the top result, the unreleased cards, the versions list). The start page is titled "Search" and its field has no tinted backdrop. Under the title it says in one line what Search is for and lists the three steps (search every source, save to your library, stream it from there). An artist page groups the releases the server sent by their `record_type` into Albums (an unknown type too), Singles and EPs, and Compilations, in the server's order and with an empty group left out (`core/releases.ts`). Result and detail screens show artwork through the shared `Thumb`, which sets the title as a typographic sleeve (initials for an artist) when there is no image.

A button with visible text carries no `aria-label` that leaves the text out: an accessible name must contain what is shown. So the states of Save that are not actions (Saving…, Saved, In library) are a `.pill` that is not a button, the hero buttons of a detail page have their text as their name, and only an icon-only button (a result row's play, add to playlist and favourite) has a label.

## Must not

- Decide who owns what. A track is in the library when the server sent `owned_track_id`; an album or artist shows the server's `owned_count`; the library tracks of an album or artist are asked for with `album_key` or `artist_key` set to the entity's `identity_key`. Never compare names.
- Sort or filter by text. Sections, order and the top result are the server's; the only client filter is by result kind.
- Record a search in the history unless the person submitted it or picked a suggestion. Typing alone would fill the history with half-typed queries.
- Send a query the server rejects: `core/searchQuery.ts` owns the minimum length and the word and character caps, and every commit goes through it.
- Build the player. Playback goes through `PlaybackPort`, which `src/web` fills from the `playback` feature.
- Show a raw status or error text. `failureReason` in `@shared/ui` words why a request failed, and the feature's own `failed` sentence in `packages/strings` says what it was doing and what to do next.
- Let a save, retry or favourite send twice: its button is disabled while that call is in flight, and a failure keeps the page as it was and can be retried.
- Show an unknown kind or status as a known one: a result of a kind this client does not know is a plain row with no link, and an unknown acquisition status reads "In library".
- Sort, filter or split the unreleased list. The full list (`/artist/:provider/:externalId/unreleased`) shows what the server sent in its order; searching inside it sends the server's `q`, and the pending list is re-asked every 10 seconds for 3 minutes.
- Parse a feature credit out of a title. A track's guests are the result's own, else Deezer's; the year is MusicBrainz's, else the result's. A failed enrichment call is quietly ignored: the page does not depend on it.
- Save an album's tracks all at once beyond 4 in flight, or save one the server already marks as owned. Save all says how many saved and how many failed, and can be pressed again.
- Send the wrong-album report twice: it is one `wrong_album` event whose `event_id` is made once per page and kept across retries, so the server drops a duplicate; the button is disabled while sending and after it, and a failure can be retried.
- Not ported yet: the unreleased sort and filter chips (the server owns order) and the `search_detail_health` telemetry.
- Send an event with its own payload keys. Impressions (`useImpressions`: one `results_shown` per search once half of a result row is in view), `result_clicked` (a tap on a result link, with its place in the whole result list), `library_add` (a save the server accepted, not a retry), `search_failed` (a search, suggestion or history call that failed, once per error), `search_degraded` (once per partial search, listing the sources that did not answer well) and the `wrong_album` report all build their event in `@shared/telemetry` (`core/discoveryEvents.ts`), whose cases in `spec/cases/telemetry/discovery-events.json` the Swift app runs too. A result's link carries the search it came from as `sid`, so the detail page can send it with `library_add` and `wrong_album`.
- Offer an unreleased card's action by its state (`unreleasedCardState`, cases in `spec/cases/search/unreleased-card.json`): play a track the library has, save (or retry) one with audio and an artist, else open its link, else its Genius page. Check again after the poll budget resets the query, so the 3 minutes of polling start over.

`TopMatchButton` is what the library's featuring page shows when nothing is in the library for an artist: it searches the name (artist and track kinds, one result) and opens the server's top match. `src/web` passes it to the featuring screen, because a feature never imports another.

The address of a search, `searchPath(query)`, lives in `@shared/routes` (this module re-exports it), so the player panel's artist link builds the same `/search?q=` without importing `search`. `FrameSearch` (a door export) is the search field of the frame's top bar: it submits through the same `useSubmitSearch` as the Search screen, so a top-bar search sends the same `search_submitted` journey, lands in the recent searches, and a query that is too short is refused with the same hint; then it opens `/search?q=`.
