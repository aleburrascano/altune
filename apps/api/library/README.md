`library` holds a user's library: tracks, playlists, featured artists and their audio files.

## Must not

- Decide a track rule in SQL or in a service: status, year, track number, evidence grade and playlist membership are decided once in `domain` (`Transition`, `NewYear`, `NewTrackNumber`, `ResolveEvidenceGrade`, `PlaylistHolding.Admit`, which `Playlist.AddTrack` also calls), and SQL takes their values as parameters, so Postgres and the memory fake cannot disagree. The playlist cap in SQL stays only as the backstop for adds that raced from the same snapshot.
- Run the work `UpdateFenced` is handed (`alongside`) outside the track write's transaction: a caller's rows must commit or roll back with the track.
- Change the columns of the view `library_track_acquisition` without its reader `download`, or let it become writable: it is the one shape of `tracks` another module may read or lock, and its cross join keeps every write to `tracks` in library's repo.
- Bump `version` outside the ledger port and the in-place verdict, or optimistic locking misses writes.
