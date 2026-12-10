`library` owns how the saved library is listed and ordered (tracks, albums, artists and playlists), and how a playlist is created, renamed, filled, emptied and deleted.

The web port of `apps/expo/src/features/library`. The Library page keeps its state in the URL (`/library?view=tracks&sort=az&q=`), so back, reload and a shared link keep it. An album or artist page (`/library/albums/:identityKey`, `/library/artists/:identityKey`) lists the library tracks asked for with `album_key` or `artist_key` set to the group's `identity_key`; a playlist page is `/library/playlists/:playlistId`. `LibraryProvider` hands the screens their ports; `src/web` builds them. `AddToPlaylistSheet` is the one piece another screen borrows: the root hands it to `search`, which opens it from its rows.

## Must not

- Sort or match by text. The order of every list is the `sort` the server was asked for (`recent`, `az`, or `year` where it applies) and a search is the server's `q`; an unknown `view` or `sort` in the URL falls back to the default.
- Write a playlist's tracks one at a time. Adding is one batch call and so is removing, so the count the server returns stays right.
- Create a playlist without an `Idempotency-Key`. The same name keeps the same key until a create succeeds, so a retry after a dropped answer makes no second playlist.
- Report a failed delete when the track is already gone (`not-found` or `library.audio_orphaned`): the person wanted it gone.
- Delete or remove without asking first, or let a second click send twice: the confirm button and every save are disabled while the call is in flight, and a failure keeps the dialog and what was typed so it can be retried.
- Build the player. Playback goes through `PlaybackPort` (play, queue next or last, and warm the visible tracks), which `src/web` fills from the `playback` feature.
- Show a raw status or error text. `failureText` in `@shared/ui` words every failure and says what to do next.
- Show an unknown acquisition status as a known one: it reads "In library".
- Not ported (the Expo web build has no screen for them, or they need the player or the device): reorder (the endpoint exists, the Expo app never calls it), favourites (the Expo library does not list them), multi-select, offline pinning, the featuring screen, and shuffle or play-all.
