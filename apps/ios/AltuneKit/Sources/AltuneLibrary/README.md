`AltuneLibrary` owns the person's saved library: how its tracks, albums, artists and playlists are listed, searched and paged, how playlists are made and changed, the featuring list, deleting tracks one at a time or many at once, and the two Settings actions that change data on the server (the featured-artist backfill and clearing the search history).

It is the Swift port of `apps/web/src/features/library` and `apps/web/src/features/settings`, with the same server calls. The app target holds the screens; they take plain values and closures from the models here.

- `Core/`: plain values and functions (`LibraryEntry`, `LibraryChip`, `LibrarySort`, `PlaylistRules`, `LibraryDisplay`, and `ChangeWatch`, which tells a screen whether the server's change count moved since it last looked, so it reloads once per change). Imports only `AltuneShared`, `AltuneStrings` and Foundation.
- `Ports/`: what the models need from outside: `LibraryContentServer`, `PlaylistsServer`, `MaintenanceServer` and `LibraryDownloads`, which sends a retry. The app fills it with `LibraryRetries` from `AltunePlayerWiring`, so `AltuneDownload` sends every retry and its list follows it.
- `Shell/`: the observable models, all made by `LibraryFeature`. `LibraryModel` owns the tab, sort and search and makes one list for the tab that shows. `PagedList` appends pages by offset. `TrackListModel` is the tracks list of one scope (all, an album or an artist) with its `TrackSelection` (multi-select and bulk delete), `TrackActions` (delete and retry for one track; each song keeps its own refused retry until it is retried or the person leaves the screen) and `PlaybackActions`; it polls while a track downloads, and looks again after a retry. `PlaylistsModel` and `PlaylistDetailModel` are the playlists (the page's changes go through `PlaylistsModel`, so one runs at a time; the page polls too), `AddTracksModel` picks tracks for one playlist (search with a pause, a choice that survives it, the add), `FeaturingModel` is the featuring list (it polls too), `MaintenanceModel` is backfill and clear history and `AppearanceModel` is the system, light or dark choice, kept through an `AppearanceStore`.
- `Adapters/`: the only part that knows the generated client. `LiveLibrary.servers` builds the three servers on one client.

## The server owns the rules

The order of every list is the `sort` the server was asked for (`recent`, `az`, or `year` where the tab has it) and a search is the server's `q`. The tracks of an album or artist are asked for with `album_key` or `artist_key` set to the group's `identity_key`. Nothing here sorts, filters or matches by text.

## Playlist writes

- Adding and removing are one batch call each (`POST .../tracks/batch`, `DELETE .../tracks`), so the count the server returns stays right. Exactly one track is added through its own route (`POST .../tracks`; a 409 reads as skipped), but one removal is still the batch `DELETE .../tracks`, as on the web, so the toast shows the count the server returns.
- `PlaylistDetailModel.move` sends the whole new order to `PATCH .../tracks/reorder`, one step up or down, and reads the playlist again.
- A create always sends an `Idempotency-Key`. `PlaylistsModel` keeps the key of a create that has not succeeded, so the same name sent again after a lost answer makes no second playlist; a different name gets a new key, and a success retires the key. The OpenAPI spec declares the header on `POST /v1/playlists`, so the generated client sends it.
- One playlist change runs at a time; a second one sends nothing and says `busy`.

A playlist name is limited to 100 bytes of UTF-8, not 100 characters: the server counts bytes (`validatePlaylistName` in `apps/api/library/internal/core/playlist.go`), so `PlaylistRules.checkName` does too, and says that accented, non-Latin and emoji characters count as 2 to 4 each.

## Playing

The screens ask the player through `LibraryPlayback` (play a track among its list, play all, shuffle, add to queue). `PlaybackActions` hands it only the tracks that are ready, reads every page of a list before play all or shuffle (so "all" is all; when a page fails it uses what loaded and says so), and keeps the notice the player returns. `LibraryFeature` takes the player, and `NoLibraryPlayback` is the default: it starts nothing and says "The player is coming soon.". `LibraryPlayer` in `AltunePlayerWiring` is the player's answer (play from a track, play all, shuffle, add to queue) and is passed to `LiveLibrary.feature(playback:)` in the composition root.

## Bulk delete

`BulkDelete` keeps at most 4 requests in flight, and starts none after 60 seconds (read from the `WallClock`, never slept on). A track the server says is already gone counts as deleted. Tracks that failed stay selected so the person can try again, and the message counts what is left and says why. Stopping the run (cancelling its task) sends no more and shows no failure. The confirm step is the screen's.

## Unknown values from the server

`EnumFallbackMiddleware` replaces an unknown acquisition status with `pending` (shared rule in `AltuneAPI/EnumRules.swift`), so the row reads "Downloading…" and the list looks again every 5 seconds while it is open.

## Failures

A reply that is not a success becomes a `RequestFailure` from `AltuneShared`, the same one `AltuneSearch` uses (`RefusalMiddleware` in the transport, then the adapter). `RequestFailure.reason` words each one, and each action's `*.failed(reason:)` string says what to do next. A call the person left (cancelled) shows nothing.

## Must not

- Import SwiftUI or any UI or device framework.
- Decide order, ownership or matches. Only send the `sort` and `q` the person chose.
- Write a playlist's tracks one at a time, or create a playlist without an idempotency key.
- Report a failed delete when the track or playlist is already gone.
- Let a delete, retry or playlist change send twice while the first is in flight.
- Read the clock or sleep other than through `WallClock`.

## Not ported yet

Playing (the hooks are there, the player is not: `AltunePlayback` and the player screens), offline pinning (`AltuneOffline`) and favourites (the library does not list them).

The fakes for the screen tests are in `AltuneLibraryTesting` (with `CallLog` and `Gate` from `AltuneTestSupport`).
