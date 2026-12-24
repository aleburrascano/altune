`download` gets each saved track a playable audio file of the right recording.

It hides where the audio comes from and how it is reached (yt-dlp, InnerTube, file hosts): sources break and change often, so no caller names one, and a source is swapped here alone.

## Must not

- Decide a track's status in `library`: the library half of the track ledger comes in through `Deps.Library` and `download` joins its own upgrade state to it, so the two never disagree about a track.
- Treat `TrackLedger.Get` as one snapshot: it reads download's evidence in a second query, so the evidence can come from a later version of the track than the library half, which is harmless while every write is fenced by its claim.
- Let `library` grade a track or store its evidence: `download` grades an in-place verdict from its own `download_acquisition_evidence`, and `library` only guards the checked file, so one rule decides it.
- Keep state without a database: `Deps.Database` and `Deps.InPlaceVerdicts` are required, so production never falls back to memory state.
- Send a pipeline event to `monitoring` from the download path: events leave in `Completion.Events`, are written to `download_event_outbox` in the transaction that completes the track, and the relay job hands them on later, so a crash between the two loses none.
- Give NULL in the 11 progress columns of `download_upgrade_state` a meaning of its own: NULL is never set, or reset, and reads as zero, so no write must tell an unset value from a cleared one.
- Let `shell` or `core` know the stored JSON shape of evidence: it lives in `adapters/evidence`, where its tests fix the keys.
- Read a running download without a stage as one that has not started: the stage lives in the memory of the process that runs the job, so a restart, or a second process, lists the song without it until the next live event.
- Hand a caller its scheduler or an adapter: `Module` schedules, reports and stops the same way whether downloads run or not, so no caller checks first or reaches inside.
