`playback` holds the queue snapshot a user resumes playback from, and the lyrics the player shows.

It hides how snapshots are ordered: each save is stamped with the database clock minus how long its request waited, so a slow save never replaces a newer one, and an erased queue refuses any save stamped before the erasure or within one database call's timeout after it, so a save still in flight cannot bring back a deleted account's queue.

Lyrics (`GET /v1/playback/lyrics`, and `GET /v1/discovery/lyrics` with its old codes until the old search goes) come from Deezer: the track found by artist and title, then its lyrics with one anonymous token, fetched again once when refused and a minute before its `exp`. Found lyrics stay in Redis 90 days and a miss 24 hours, under the keys search wrote, so its entries are still read, and each read counts a cache hit or miss (`playback_lyrics_cache_hits_total`, `playback_lyrics_cache_misses_total`); a failed call answers empty lyrics marked `degraded` and is asked again. One person gets 180 requests at once, then one every third of a second.

## Must not

- Own track data: the current track on resume comes through the `TrackSource` port that `app/internal/adapters/playbackfromlibrary` serves from `library`, so a track edit shows on resume with no copy to keep in step.
- Log the queue's contents, only the user id: track ids and source names show what a person listens to. A lyrics failure logs the Deezer track id, never the title or artist asked for.
