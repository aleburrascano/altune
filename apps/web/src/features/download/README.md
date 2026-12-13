`download` owns how a track's download progress is followed and shown (the live bar and the downloads list), the server event stream that feeds it, and the retry of a failed download.

The web port of `apps/expo/src/features/download` and of the acquisition part of `shared/events`. Saving a track already makes the server acquire it (`search` and `library` send the save and show the status); this module shows the progress. `GET /v1/events` is read with `fetch` and a stream reader (`adapters/http/streamHttp.ts`), the Bearer token coming from the same source the api client uses. `shell/eventStream.ts` parses the frames (`core/frames.ts`), reconnects with backoff and `Last-Event-ID`, honours `Retry-After`, and treats 60 seconds of silence as a dead connection. `core/lifecycle.ts` (`nextLifecycle`) is the one table that decides which events are stale, how a finished entry lingers and what sign-out clears. `DownloadsDock({children})` (wrapped around the frame by `src/web`, so only while signed in) is the provider: it opens the stream, owns whether the list dialog is open, draws the list, the live status and a notice while the stream is down, and renders its children; leaving the frame aborts the stream and clears every entry. Two views inside it show the same state: `DownloadsCard` (the rail card: summary heading, up to three rows with the three-part progress, Retry on a failed row, "See all") and `DownloadsStrip` (the phone strip above the player). Both draw only while an entry exists, both open the list through the dock, and the stylesheet shows one of them per width.

Retry is `POST /v1/tracks/{trackId}/retry`, as in Expo: it restarts a failed track. `/reacquire` is not used because it replaces the audio of a track that already has some and answers 409 `reacquire_not_ready` for a failed one. Each documented refusal (409 in flight or not failed, 429 cooldown or throttled, 503 paused, shutting down or unavailable, 404, no answer) has its own words in `core/retry.ts`.

The frame parser, the lifecycle table, the frame-to-signal table, the bar heading and the reconnect arithmetic are held to `spec/cases/download/*.json` (the `frames`, `lifecycle`, `signals`, `barDisplay` and `stream` tests, loading through `__tests__/sharedCases.ts`), which the Swift app runs too; change a rule there first.

A frame the module does not know is ignored and logged; a progress stage it does not know is ignored; a playlist frame is offered first to the `onLibraryFrame` callback that `src/web` fills from `library`, which answers whether it applied the frame in place; only an unclaimed library frame refreshes the library queries through `onLibraryChanged`, never by importing `library`. The `reason` of a failed or replace-failed frame is kept beside the lifecycle (`reasons`, only while the entry is failed), and the list shows it in words (`core/failureReason.ts`: a known code gets its sentence, anything else the generic one, and the detail after the code is never shown).

## Must not

- Keep a second guard for stale events outside `nextLifecycle`.
- Hold state at module level: the store, its timers and the stream belong to one `DownloadsService`, so sign-out clears them for the next account.
- Let a view import the network layer or touch timers: views get a `DownloadsService`.
- Import another feature: the library refresh goes out through `onLibraryChanged` and `onLibraryFrame`.
- Show a failed download as done, or drop it while another is running: it lingers for a few seconds.
- Send one retry twice: the service shares the running call for the same track and the button is disabled while it runs.
- Not ported: the audio-cache invalidation listener, telemetry, artwork (the events carry none), the offline downloads (`offline`).
