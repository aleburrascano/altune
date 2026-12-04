`playback` holds the queue snapshot a user resumes playback from.

## Must not

- Own track data: the current track on resume comes through the `TrackSource` port that `app/internal/adapters/playbackfromlibrary` serves from `library`, so a track edit shows on resume with no copy to keep in step.
