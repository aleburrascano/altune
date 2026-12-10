`AltuneLibrary` owns the person's saved library: how its tracks, albums, artists and playlists are listed, searched and paged, how playlists are made and changed, the featuring list, deleting tracks one at a time or many at once, and the two Settings actions that change data on the server (the featured-artist backfill and clearing the search history).

It is the Swift port of `apps/web/src/features/library` and `apps/web/src/features/settings` (which ported `apps/expo/src/features/library`), with the same server calls. The app target holds the screens; they take plain values and closures from the models here.

- `Core/`: plain values and functions (`LibraryEntry`, `LibraryChip`, `LibrarySort`, `PlaylistRules`, `LibraryDisplay`). Imports only `AltuneShared` and Foundation.
- `Ports/`: what the models need from outside: `LibraryContentServer`, `PlaylistsServer` and `MaintenanceServer`.
- `Shell/`: the observable models, all made by `LibraryFeature`. `LibraryModel` owns the tab, sort and search and makes one list for the tab that shows. `PagedList` appends pages by offset. `TrackListModel` is the tracks list and polls while a track downloads. `TrackSelection` is multi-select and bulk delete, `TrackActions` is delete and retry for one track, `PlaylistsModel` and `PlaylistDetailModel` are the playlists, `FeaturingModel` is the featuring list and `MaintenanceModel` is backfill and clear history.
- `Adapters/`: the only part that knows the generated client. `LiveLibrary.servers` builds the three servers on one client.

## The server owns the rules

The order of every list is the `sort` the server was asked for (`recent`, `az`, or `year` where the tab has it) and a search is the server's `q`. The tracks of an album or artist are asked for with `album_key` or `artist_key` set to the group's `identity_key`. Nothing here sorts, filters or matches by text.

## Playlist writes

- Adding and removing are one batch call each (`POST .../tracks/batch`, `DELETE .../tracks`), so the count the server returns stays right.
- A create always sends an `Idempotency-Key`. `PlaylistsModel` keeps the key of a create that has not succeeded, so the same name sent again after a lost answer makes no second playlist; a different name gets a new key, and a success retires the key. The OpenAPI spec declares the header on `POST /v1/playlists`, so the generated client sends it.
- One playlist change runs at a time; a second one sends nothing and says `busy`.

## Bulk delete

`BulkDelete` keeps at most 4 requests in flight, as the Expo app does, and starts none after 60 seconds (read from the `WallClock`, never slept on). A track the server says is already gone counts as deleted. Tracks that failed stay selected so the person can try again, and the message counts what is left and says why. Stopping the run (cancelling its task) sends no more and shows no failure. The confirm step is the screen's.

## Unknown values from the server

`EnumFallbackMiddleware` replaces an unknown acquisition status with `pending` (shared rule in `AltuneAPI/EnumRules.swift`), so the row reads "Downloading…" and the list looks again every 5 seconds while it is open.

## Failures

A reply that is not a success becomes a `RequestFailure` from `AltuneShared`, the same one `AltuneSearch` uses (`RefusalMiddleware` in the transport, then the adapter). `RequestFailure.message(whileTrying:)` words each one and says what to do next. A call the person left (cancelled) shows nothing.

## Must not

- Import SwiftUI or any UI or device framework.
- Decide order, ownership or matches. Only send the `sort` and `q` the person chose.
- Write a playlist's tracks one at a time, or create a playlist without an idempotency key.
- Report a failed delete when the track or playlist is already gone.
- Let a delete, retry or playlist change send twice while the first is in flight.
- Read the clock or sleep other than through `WallClock`.

## Not ported yet

Play-all and shuffle, offline pinning and the player (they need `AltunePlayback` and `AltuneOffline`), reorder (the endpoint exists; the Expo app never calls it) and favourites (the Expo library does not list them).

The fakes for the screen tests are in `AltuneLibraryTesting` (with `CallLog` and `Gate` from `AltuneTestSupport`).
