`playlists` owns how a playlist is created, renamed, filled and deleted.

## Must not

- Write a playlist's tracks one at a time. Every membership change is a batch, so the server applies it in one step and the list count stays right.
- Create a playlist without an idempotency key. A retry after a dropped answer would otherwise make a second playlist.
- Type a cache key by hand. Every key comes from `playlistKeys` in `@shared/query`, because server events patch the same keys.
- Reach library or detail. They call it through a bridge in `mobile`, so each feature changes alone.
