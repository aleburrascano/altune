`library` owns how the saved library is listed and sorted, and how a playlist is created, renamed, filled and deleted.

## Must not

- Define the query keys that other modules or server events use: they invalidate the library's lists, so the keys stay in `@shared/query` until each owner can reach them another way.
- Report a failed delete when the track is already gone (`not-found` or `library.audio_orphaned`): the person wanted it gone, so the failure alert would put a deleted track back in the list.
- Word a failed re-acquire of a missing track as a retryable failure: the track no longer exists, so a retry can never work. The library drops it from its caches and says it is no longer there.
- Write a playlist's tracks one at a time. Every membership change is a batch, so the server applies it in one step and the list count stays right.
- Create a playlist without an idempotency key. A retry after a dropped answer would otherwise make a second playlist.
- Type a playlist cache key by hand. Every key comes from `playlistKeys` in `@shared/query`, because server events patch the same keys.
- Reach search, download, offline or playback. They meet it through a bridge in `mobile`, so each module changes alone. The playlist part is handed to the library screens by `libraryPlaylists`, and `searchToLibrary` hands the playlist sheet to the detail screens.
