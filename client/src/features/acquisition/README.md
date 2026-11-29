`acquisition` owns how a track's download progress and retry are tracked and shown.

## Must not

- Keep a second guard for stale events in a store or a hook: `nextLifecycle` is the one table, and two guards would disagree about which server event to drop, so the bar and the track status would show different states.
- Hold the status store, the download store, its timers, the failure tally or the audio-replaced listeners at module level: each user and each test needs a fresh instance, and sign-out must clear them so the next account never sees the previous account's downloads.
- Let `ApiError`, `NetworkError` or any wire type leave `adapters/http`: the port returns `AcquisitionFailure`, so the features that retry a track word and log a failure without knowing how the request travelled.
- Show a failed download as done, or drop it while another download is still running: the bar keeps a failed entry for a few seconds so the user can read that it failed.
