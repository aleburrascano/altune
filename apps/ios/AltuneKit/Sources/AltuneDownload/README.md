`AltuneDownload` owns how a person follows the download of a song to its end.

It hides how the server tells what happens to a download. The news comes live, late, twice, out of order or only when asked for. The rest of the app sees rows that are right.

It also runs `GET /v1/events`, the one event stream of the app, and says when the library changed.

## Use

```swift
let downloads = LiveDownloads.service(
    LiveDownloads.Server(url: baseURL, transport: transport, tokens: tokens),
    on: LiveDownloads.Device(
        session: .shared, clock: clock, timers: SystemTimers(),
        warn: { logger.warning("\($0)") }),
    hooks: DownloadHooks(
        onLibraryChanged: { invalidator.invalidate() },
        onAudioReplaced: { offline.audioReplaced(trackID: $0.value) },
        reporting: DownloadReporting(
            onStateChanged: { acquisitions.stateChanged($0) },
            onEnding: { acquisitions.ending($0) })))

downloads.connect()
let bar = downloads.state.bar
await downloads.retry(trackID)
downloads.disconnect()
```

Call `connect` when the signed-in screens appear and `disconnect` when they leave: everything is forgotten then, so nothing reaches the next account. Call `pause` in the background and `resume` back in front.

## Why it works this way

The web module `apps/web/src/features/download` follows the same rules, and its README gives the reasons for them. `spec/cases/download/` holds the rules that both apps run: change a rule there first. What follows is only true here, or easy to break here.

- One `Session` lives for one sign-in. It owns the stream, the retries, the status checks and their timers. Sign-out ends its `Lifetime`, so none of them starts again and a late answer finds it over. The timers that move a finished row on belong to `DownloadsStore`, which outlives a sign-in. The `signedOut` event stops them with the rows.
- In the background the stream stops and no running song is asked about, because iOS suspends the app and music can keep it awake for hours. The rows stay. Back in front, the stream goes on from the last event, and each running song is owed one answer.
- After lost events each running song is owed one answer too. It is asked again every 10 seconds after an error, and while the server says that a replace still runs. More events that are lost within 10 seconds wait for the next round, or a server that sends broken frames would cost a request for each song and each frame.
- The songs that already run are asked for each time the stream is live: after a sign-in, a reconnect and a return to the front. The web's README gives the rules for the answer, for a list that is only a part of the running songs, and for the cases where the line about more downloads stays too long. Here a row has no identity to compare, so `RunningList` notes which failures were shown at the question and strikes out each one that changes before the answer.
- An answer counts only if nothing changed that song since the question. If something did, the song is asked about again. The attempt can't replace this rule, because an answer can be old within one attempt.
- `LifecycleState.Track` keeps the attempt of a song beside its row, so it stays when the row leaves. The guard at the top of `Lifecycle.next` is the only place that compares attempts. News without a number skips it and follows the rules from before the number.
- At most six questions are open. A song that has just ended goes first, because its usage event waits for the answer. At most 256 of those wait, and the oldest one then ends as its event said.
- A live completion always calls `onAudioReplaced`, also when the row drops it as out of date. A second download of an offline file costs less than old audio that stays.
- `onEnding` is called when a song ends, and hands back what to call once the server has confirmed it. A retry that is tapped between the two keeps its own end.
- `URLSession.bytes` does not exist on Linux. The request and the reading of bytes are in `EventsRequest` and `TextChunks`, so Linux tests them. Only `URLSessionStreamOpener`, `LiveDownloads.Device` and `LiveDownloads.service` need an Apple platform, so CI runs them only in the simulator (`LiveDownloadsTests`). `URLSessionStreamOpenerTests` holds the fake opener to the same answers, and runs only when `swift test` runs on a Mac.
- `AltuneDownloadTesting` puts a service in one state for the screen captures. Its timers never fire, so the state stays.

## Must not

- Import SwiftUI or any UI or device framework.
- Keep a second guard for stale events outside `Lifecycle.next`.
- Start a timer outside a `Lifetime`.
- Let an answer that arrives after `disconnect` change anything for the next account.
- Let another module send a retry. The library and the search ask through their own ports, which the app fills from `DownloadsService` (`DownloadRetries.swift` in `AltunePlayerWiring`). `RetrySenderTests` fails on a second sender.
- Send one retry twice: calls for the same song share the running one. Once the song has failed again, a retry is a new one, and only its own answer counts.
- Report a usage event, or ask for a status, for an event that the table drops.
- Hand the store or an adapter to the app: screens read `DownloadsService.state`.
- Pin or store files: `AltuneOffline` does that, and acts on `onAudioReplaced`.
- Wait on the real clock in a test: tests move `ManualScheduler` by hand and wait with the bounded `eventually`.
