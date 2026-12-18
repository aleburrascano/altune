`playback` holds the queue snapshot a user resumes playback from.

It hides how snapshots are ordered: each save is stamped with the database clock minus how long its request waited, so a slow save never replaces a newer one, and an erased queue refuses any save stamped before the erasure or within one database call's timeout after it, so a save still in flight cannot bring back a deleted account's queue.

## Must not

- Own track data: the current track on resume comes through the `TrackSource` port that `app/internal/adapters/playbackfromlibrary` serves from `library`, so a track edit shows on resume with no copy to keep in step.
- Log the queue's contents, only the user id: track ids and source names show what a person listens to.

Reviewed against vault faf369e with design, testing, behaviour, server, data-access.
