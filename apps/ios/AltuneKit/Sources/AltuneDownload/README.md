`AltuneDownload` owns how a track's download progress is followed (the live bar and the downloads list), the server event stream that feeds it, what the stream's events mean to the caches, and the retry of a failed download.

It is the Swift port of `apps/web/src/features/download`. The app target holds the screens; they read `DownloadsService.store.state` and call `retry`, `dismiss` and `clearFailed`.

- `Core/`: plain values and functions. `FrameParser` reads the `text/event-stream` format a chunk at a time. `Lifecycle.next` is the one table that decides which events are stale, how a finished entry lingers (500 ms finishing, 1.2 s done) and what sign-out clears. A failed entry stays until its retry starts or the person dismisses it, and at most 256 stay. `Signals.of` says what a frame means: a lifecycle event, a library refresh, and the track whose audio was replaced. `BarDisplay` is what the live bar says (aggregate phase, heading, label, filled segment) for `LifecycleState.items`, which keeps the order tracks first appeared in. `StreamTiming` holds the reconnect backoff, the `Retry-After` reading and the 60 s silence limit. `RetryRefusal` has the words for each refusal, and an entry keeps its refusal until its next retry, start or failure. A song that is no longer in the library offers no Retry (`offersRetry`). Imports only `AltuneShared`, `AltuneStrings` and Foundation.
- `Ports/`: `StreamOpener` (open `GET /v1/events`), `AcquisitionPort` (retry, and `status`, which reads `GET /v1/tracks/{trackId}/status`: `DownloadsService.check` turns a ready or failed answer into the lifecycle event the stream would have sent, and `resume` checks every track still running). The timers come through `Timers` in `AltuneShared`.
- `Shell/`: `EventStream` reconnects with backoff and `Last-Event-ID`, honours `Retry-After` and drops a connection that is silent for 60 s. `DownloadsStore` applies lifecycle events and runs the timers the table asks for. `DownloadsService` joins them: library refreshes (one per burst, 300 ms after the first frame), the audio-replaced callback, and one retry per track at a time.
- `Adapters/`: `URLSessionStreamOpener` (`URLSession.bytes`; Apple platforms only, because swift-corelibs-foundation on Linux has no `AsyncBytes`, so its request and its reading of bytes are in `EventsRequest` and `TextChunks`, which Linux tests) and `OpenAPIAcquisition` (the retry and the status, through the shared generated client).

`AltuneDownloadTesting` (a separate target, like `AltuneLibraryTesting`) holds `FrozenTimers`, `SilentStreamOpener`, `ScriptedAcquisition` and `DownloadFixtures`, which put a service in one bar state for the app's screen captures.

## Shared cases

`spec/cases/download/` (`bar-display.json`, `frames.json`, `lifecycle.json`, `refusal.json`, `signals.json`, `stream.json`) is the one source of the bar, frame, lifecycle, refusal, signal and timing rules. The web tests (`features/download/__tests__/barDisplay.test.ts`, `frames.test.ts`, `lifecycle.test.ts`, `shownDownloads.test.ts`, `signals.test.ts` and `stream.test.ts`, loading through `sharedCases.ts`; `scripts/check/shared-cases.mjs` fails when a case file is loaded by no test) and `AltuneDownloadTests/SharedCasesTests.swift` run the same files. `audioReplacedTrackID` is Swift's own: the web has no audio cache.

## Must not

- Import SwiftUI or any UI or device framework.
- Keep a second guard for stale events outside `Lifecycle.next`.
- Wait on the real clock in a test: tests move `ManualScheduler` by hand and wait with the bounded `eventually`.
- Let a retry send twice, or let an answer that arrives after `disconnect` change the next account's bar.
- Not here: pinning and offline files (`AltuneOffline`), which act on `onAudioReplaced`.
