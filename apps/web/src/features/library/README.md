`library` owns how the saved library is listed and ordered (tracks, albums, artists and playlists), and how a playlist is created, renamed, filled, emptied and deleted.

The web port of `apps/expo/src/features/library`. The Library page keeps its state in the URL (`/library?view=tracks&sort=az&q=`), so back, reload and a shared link keep it. An album or artist page (`/library/albums/:identityKey`, `/library/artists/:identityKey`) lists the library tracks asked for with `album_key` or `artist_key` set to the group's `identity_key`; a playlist page is `/library/playlists/:playlistId`; the featuring page is `/library/featuring?name=&mbid=&deezer_id=` (the tracks of the library that feature that artist, from `GET /v1/tracks/featuring`). The tracks list has Play all, Shuffle and a Select mode with a bar for add to playlist, add to queue and delete. `LibraryProvider` hands the screens their ports; `src/web` builds them. The featuring page's back link goes back one entry when the person came from another page of the app, and to the library when the page was opened directly; when nothing in the library features the artist, it shows the `explore` slot that `src/web` fills from `search` (a search of the name that opens the top match). `AddToPlaylistSheet` is the one piece another screen borrows: the root hands it to `search`, which opens it from its rows.

## Must not

- Sort or match by text. The order of every list is the `sort` the server was asked for (`recent`, `az`, or `year` where it applies) and a search is the server's `q`; an unknown `view` or `sort` in the URL falls back to the default.
- Write a playlist's tracks one at a time. Adding is one batch call and so is removing, so the count the server returns stays right.
- Create a playlist without an `Idempotency-Key`. The same name keeps the same key until a create succeeds, so a retry after a dropped answer makes no second playlist.
- Report a failed delete when the track is already gone (`not-found` or `library.audio_orphaned`): the person wanted it gone.
- Delete or remove without asking first, or let a second click send twice: the confirm button and every save are disabled while the call is in flight, and a failure keeps the dialog and what was typed so it can be retried.
- Build the player. Playback goes through `PlaybackPort` (play, queue next or last, and warm the visible tracks), which `src/web` fills from the `playback` feature.
- Show a raw status or error text. `failureReason` in `@shared/ui` words why a request failed, and the feature's own `failed` sentence in `packages/strings` says what it was doing and what to do next.
- Show an unknown acquisition status as a known one: it reads "In library".
- Load only part of the library and call it "all". Play all and Shuffle fetch every remaining page first; when a page fails they play what loaded and say so.
- Report a bulk delete as done while any track failed: the dialog stays open, the selection shrinks to the tracks that failed, and Delete retries only those.
- Send a bulk delete all at once: at most 4 deletes are in flight (`core/bounded.ts`), as in the Expo app. Add to queue is not a request: it hands the tracks to the in-memory player, so it needs no cap.
- Not ported (the Expo web build has no screen for them, or they need the player or the device): reorder (the endpoint exists, the Expo app never calls it), favourites (the Expo library does not list them), and offline pinning.
