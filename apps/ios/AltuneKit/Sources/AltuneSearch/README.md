`AltuneSearch` owns how a query becomes the suggestions, recent searches and sectioned results a person sees, and what the track, album and artist pages show and let them do: favourite, save to the library, retry a failed download and ask the player to play.

It is the Swift port of `apps/web/src/features/search` (which ported `apps/expo/src/features/search`), with the same server calls. The app target holds the screens; they take plain values and closures from the models here.

- `Core/`: plain values and functions (`Hit`, `SearchQuery`, `SaveState`, `NextPage`, `ResultRowValue`). Imports only `AltuneShared`, `AltuneStrings` and Foundation.
- `Ports/`: what the models need from outside, named for the need: `SearchServer`, `DetailServer`, `FavoritesServer`, `LibraryServer` and `PlaybackPort`. `PlayerComingSoon` is the playback port until the player exists.
- `Shell/`: the observable models. `SearchModel` owns the text, the committed query, the suggestions and the recent searches, and makes one `ResultsModel` per committed query. `TrackDetailModel`, `AlbumDetailModel` and `ArtistDetailModel` each resolve their hit again with one kind-filtered search of the recovery query, as the web pages do. `RowActions` owns save, retry, favourite and play, and builds the row values. `TopMatchModel` finds the page a name leads to (one artist-or-track search, limit 1, the first hit), which the library's empty featuring page opens.
- `Adapters/`: the only part that knows the generated client. `LiveSearch.servers` builds the four servers on one client.

## Favourites

`FavoritesModel` lists the person's favourites (the count is the server's `total`) and removes one. `FavoritesView` groups them as artists, albums, songs and playlists, keeps the server's order inside a group and leaves out an empty group and a kind it does not know. `FavoriteEntry.opening` says where a row goes: the detail screen when it has a source and its kind has one, otherwise a search for "title subtitle" (a playlist, or a favourite saved before sources were stored). A favourite toggled anywhere sends `Hit.favoriteSource`: the first source with an external id, never provider "unknown".

## Ownership comes from the server

A track is in the library when the server sent `owned_track_id`; an album or artist shows the server's `owned_count`; the library tracks of an album or artist are asked for with `album_key` or `artist_key` set to the hit's `identity_key`. Nothing compares names.

## Unknown values from the server

The generated enums are closed, so one value the app does not know would fail the whole reply. `EnumFallbackMiddleware` (in `AltuneAPI`) therefore replaces an unknown value of each enum field with a fallback before the client decodes it, using the shared rules in `AltuneAPI/EnumRules.swift`. `AltuneAPITests/SpecCoverageTests` fails when the spec has an enum field on a reply the client decodes that has no rule. The fallbacks:

- a result kind the app does not know (or `playlist`) becomes a plain row with no link;
- a source whose provider the app does not know is dropped, so a hit with no other source is a plain row too;
- an unknown acquisition status on a library track reads "Downloading…" (the shared rule says pending, so the page looks again every 5 seconds for as long as it is open, and stops when the person leaves it);
- an unknown suggestion kind reads "Search".

## Failures

A reply that is not a success becomes a `RequestFailure` (from `AltuneShared`) in the transport (`RefusalMiddleware`), so no screen reads a status. `RequestFailure.reason` words each one, and each screen's `*.failed(reason:)` string says what to do next. A call that the person left (cancelled) shows nothing.

## Must not

- Import SwiftUI or any UI or device framework.
- Decide who owns what, sort or filter by text. Sections, order and the top result are the server's; the only client filter is by result kind.
- Record a search in the recent searches unless the person submitted it or picked a suggestion or a recent search.
- Send a query the server rejects: `SearchQuery` owns the minimum length and the word and character caps, and every commit and every detail lookup goes through it.
- Let a save, retry or favourite send twice: `RowActions` ignores a second call for a key while the first is in flight, and a failure keeps the page as it was.
- Read the clock or sleep other than through `WallClock`.

## Enrichment, save-all, the unreleased list and the wrong-album report

- `EnrichmentModel` asks for the MusicBrainz year and the Deezer guests of a track or album page. MusicBrainz's year wins over the result's year; the result's own guests win over Deezer's. A failed call is ignored: the page does not depend on it.
- `AlbumSaver` saves every unsaved track of an album, at most `SaveAll.maximumInFlight` (4) at a time, and says "Saved N to your library." or "Saved N, but M could not be saved. Try again."
- `UnreleasedListModel` is the full list of an artist's unreleased tracks. The filter box sends the server's `q` after 250 ms of quiet and drops an answer to a query that was replaced; a pending list is asked again every 10 seconds for 180 seconds, then offers "Check again".
- `WrongAlbumModel` sends one `wrong_album` event. Its `event_id` is made once per page and kept across retries, so the server drops a duplicate. The report's details travel in the event's generated `payload`.

## Telemetry signals

`SearchSignals` is the port the telemetry adapter in `AltunePlayerWiring` fills: results shown, track created, add failed, retry, typed search, row shows added, suggest requested, suggestions shown, suggestion picked, search left, page requested and history read. The module never imports `AltuneTelemetry`.

`results_shown` differs from the web on one point: the web sends it when half of a row has been in view (`useImpressions`), while iOS sends it when the first page with results has loaded. The deployment target is iOS 17 and `onScrollVisibilityChange` needs iOS 18, so no row visibility is read; `results_shown` therefore counts every loaded first page, whether or not the person scrolled to a row.

## Not ported yet

The featuring pages (a guest on a track page searches for that name for now), "add to playlist" (it belongs to `library`), and the Expo search state that survives a restart.
