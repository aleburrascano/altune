`library` holds a user's library: tracks, playlists, featured artists and their audio files.

## Must not

- Decide a track rule in SQL or in a service: status, year and track number are checked once in `domain` (`Transition`, `NewYear`, `NewTrackNumber`), and SQL takes their values as parameters, so Postgres and the memory fake cannot disagree.
- Bump `version` outside the ledger port and the in-place verdict, or optimistic locking misses writes.
