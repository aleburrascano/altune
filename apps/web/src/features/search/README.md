`search` owns how a query becomes the suggestions, history and sectioned results a person sees, and what the track, album and artist pages show and let them do: favourite, save to the library, retry a failed download, and ask the player to play.

The web port of `apps/ios/src/features/search`. The query lives in the URL (`/search?q=`), so back, reload and a shared link keep it. A detail page is `/track|album|artist/:provider/:externalId?q=<title and artist>`: the page finds its result again with one search of that `q`, kind-filtered, and picks the hit whose source matches the ids in the path. `SearchProvider` hands the screens their ports; `src/web` builds them.

The "Add to playlist" button on a library track opens the sheet that `SearchProvider` receives as its `playlistSheet` prop; `src/web` supplies the `library` one, because a feature never imports another.

## Must not

- Decide who owns what. A track is in the library when the server sent `owned_track_id`; an album or artist shows the server's `owned_count`; the library tracks of an album or artist are asked for with `album_key` or `artist_key` set to the entity's `identity_key`. Never compare names.
- Sort or filter by text. Sections, order and the top result are the server's; the only client filter is by result kind.
- Record a search in the history unless the person submitted it or picked a suggestion. Typing alone would fill the history with half-typed queries.
- Send a query the server rejects: `core/searchQuery.ts` owns the minimum length and the word and character caps, and every commit goes through it.
- Build the player. Playback goes through `PlaybackPort`; until the player ships, `createPlayerComingPort` tells the person it is coming.
- Show a raw status or error text. `failureText` in `@shared/ui` words every failure and says what to do next.
- Let a save, retry or favourite send twice: its button is disabled while that call is in flight, and a failure keeps the page as it was and can be retried.
- Show an unknown kind or status as a known one: a result of a kind this client does not know is a plain row with no link, and an unknown acquisition status reads "In library".
- Not ported yet: enrichment panels (MusicBrainz and Deezer), the featuring pages, save-all for an album, the full unreleased list and its versions sheet, impressions and health telemetry.
