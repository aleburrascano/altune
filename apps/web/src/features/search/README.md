`search` turns what a person types into music they can save, favourite or play.

The module also serves the start page, the Favourites page and the button the library's featuring page shows when nothing in the library features an artist. Search stays one module: ticket #4481 builds "Find music" and "View an artist's discography" as parts inside it, not as new modules.

## Use

`src/web` builds the ports and the screens' playlist sheet, and places the screens:

```tsx
<SearchProvider ports={createSearchPorts(client, player)} playlistSheet={AddToPlaylistSheet}>
  <Route path={SEARCH_PATH} element={<SearchScreen />} />
  <Route path={SEARCH_ROUTE_PATTERNS.track} element={<TrackScreen />} />
</SearchProvider>;
```

The ports also carry the two browser powers the module uses: `newEventId`, which makes the `event_id` of a wrong-album report, and `watchVisibility`, which tells the screen when a result row is in view. The root wiring fills them with `crypto.randomUUID` and `IntersectionObserver`, and a test passes its own.

The playlist sheet, the player behind `PlaybackPort` and the featuring page that shows `TopMatchButton` belong to other features. `src/web` passes them in, because a feature never imports another. When settings clears the history, `src/web` calls `searchHistoryChanged(queries)`, so the cached list is asked again without knowing how it is cached.

## Addresses

The query lives in the address (`searchPath(query)` from `@shared/routes`, `/search?q=`), so back, reload and a shared link keep it. A detail page is `/track|album|artist/:provider/:externalId?q=<title and artist>[&sid=<search id>]`: a song or artist page finds its result again with one search of that `q`, of that kind, and picks the result whose source matches the ids in the path. A link from a result carries the search it came from as `sid`, so the page can send it with `library_add` and `wrong_album`. An artist page of `/artist/youtube/:externalId` asks `/v1/search/artists/{channel}` with that id as the channel, and shows the sections the server sent, in its order. An album page of `/album/youtube/:externalId` searches nothing: it asks `/v1/search/albums/{album}` with that id, and shows the album and its tracks the server sent, in its order. An album page of another provider is missing. The unreleased songs of an artist page of `/artist/youtube/:externalId` come from `/v1/search/artists/{channel}/unreleased`: the rail asks for 20 and its "See all" names the `count` the server sent, and the full list asks for every song. An artist of another provider has no unreleased songs to ask for. A search of every artist's unreleased songs asks `/v1/search/unreleased`.

## Words in the code

- A hit (`Hit`) is one item the search found: a track, album, artist or playlist. The code does not call it a result, because "results" already names the ranked list of a search page (`SearchPage.results`) and the area that shows it (`view/results/`).
- Release facts (`ReleaseFacts`) are a release's year, types, genres, rating and artwork, and credits (`Credits`) are its guests, genres, label and explicit flag. The port asks for each by what it needs; the HTTP adapter gets release facts from MusicBrainz and credits from Deezer.
- An acquisition status (`AcquisitionStatus`) is how far the server has got with fetching a track's audio, and has the wire's name. Its one declaration is in `@shared/ui`, which also words it.

## Names a person can read

A button with visible text carries no `aria-label` that leaves the text out, because an accessible name must contain what is shown. So the states of Save that are not actions (Saving…, Saved, In library) are a `.pill`, not a button, and only an icon-only button has a label.

## Must not

- Decide who owns what. A track is in the library when the server sent `owned_track_id`, and a found song, an artist's top song or an unreleased song when it sent `owned`; an artist, or an album in a list, shows the server's `owned_count`, and the album page counts its tracks the server marks `owned`; the library tracks of an album or artist are asked for with `album_key` or `artist_key` set to the entity's `identity_key`. Never compare names.
- Sort or filter by text. Sections, order and the top result are the server's; the only client filter is by result kind.
- Record a search in the history unless the person submitted it or picked a suggestion. Typing alone would fill the history with half-typed queries.
- Send a query the server rejects. `core/searchQuery.ts` owns the minimum length and the word and character caps, and every query, typed or read from the address, goes through it once.
- Ask for a page of results past offset 200, the last one the server accepts.
- Send the retry of a failed download. It goes through `DownloadsPort`, which `src/web` fills from the `download` feature, so one song has one retry at a time. The answer already says why it was refused.
- Build the player. Playback goes through `PlaybackPort`.
- Show a raw status or error text. `failureReason` in `@shared/ui` words why a request failed, and the feature's own sentence in `packages/strings` says what it was doing and what to do next.
- Let a save, retry or favourite send twice, or hide its error. Its button is disabled while that call is in flight; a failure names its own song or item, undoes only its own change, and can be retried.
- Show an unknown kind or status as a known one. A result of a kind this client does not know is a plain row with no link, and an unknown acquisition status reads "In library".
- Sort, filter or split the unreleased list. The full list shows what the server sent in its order; searching inside it sends the server's `q`, and the pending list is asked again every 10 seconds for 3 minutes.
- Parse a feature credit out of a title. A track's guests are the result's own, else Deezer's; the year is MusicBrainz's, else the result's. A failed enrichment call is quietly ignored: the page does not depend on it.
- Save more than 4 of an album's tracks at once, or save one the server already marks as owned.
- Send the wrong-album report twice. It is one `wrong_album` event whose `event_id` is made once per page and kept across retries, so the server drops a duplicate.
- Build an event with its own payload keys. Every discovery event is built in `@shared/telemetry`, whose cases in `spec/cases/telemetry/discovery-events.json` the Swift app runs too.
- Pick an unreleased card's action by hand. `unreleasedCardState` decides it from the cases in `spec/cases/search/unreleased-card.json`, shared with the Swift app.
- Accept a reply the wire marks broken. A missing required field or a malformed list is refused with its field path, never read as empty.
