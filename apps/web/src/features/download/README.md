`download` owns how a person follows the download of a song to its end.

It also runs `GET /v1/events`, the one event stream of the app, and passes the library and playlist frames on. That is a second job. It belongs in a shared module, as on the server, and has not moved there yet.

## Use

```tsx
const downloads = createDownloadsService({
  opener,
  acquisition,
  scheduler,
  telemetry,
  log,
  random,
  onLibraryFrame,
  onLibraryChanged,
});

<DownloadsProvider service={downloads}>
  <DownloadsDock>
    <DownloadsCard />
    <DownloadsStrip />
  </DownloadsDock>
</DownloadsProvider>;
```

Put `DownloadsDock` around signed-in screens only: the stream opens when it appears, and everything is forgotten when it leaves. Place the card and the strip both, because the stylesheet shows one of them for each width. `src/web/wiring/downloadPorts.ts` fills the ports.

## Why it works this way

- Nothing here starts a download. The server starts one when a song is saved, so `library` and `search` send the save.
- A retry is `POST /v1/tracks/{trackId}/retry`, not `/reacquire`. That one replaces the audio of a song that already has some, and the server refuses it for a failed song.
- A failed replace is not a failed song. Its old audio still plays, so the server would refuse a retry and the row offers none.
- The server sends no artwork with its events, so no row has a cover.
- The stream has no deadline of its own. The server sends a sign of life every 25 seconds, so 60 seconds of silence means the connection is dead.
- While the stream is down, each running song is asked for by its status every 10 seconds, and once after a `resync`, which says that events were lost. An answer counts only while the row it was asked about is unchanged.
- The notice that updates are interrupted waits 3 seconds, because a normal reconnect takes about one.
- `onLibraryFrame` answers whether the library applied the frame itself. If not, `onLibraryChanged` asks for a reload. The app then reloads every query, because search results and the album and artist pages mark saved songs too, not only the library.
- The server's reason for a failure holds a code and then a detail for us. A person never sees the detail.
- `spec/cases/download/` holds the rules that the Swift app runs too. Change a rule there first.

## Must not

- Keep a second guard for stale events outside `nextLifecycle`.
- Hold state at module level: the rows, the timers and the stream belong to one `DownloadsService`, so sign-out clears them for the next account.
- Let an answer that arrives after sign-out change anything for the next account.
- Let a view import the network layer or touch timers: views get a `DownloadsService`.
- Import another feature: news for the library goes out through `onLibraryChanged` and `onLibraryFrame`.
- Show a failed download as done, or drop it while another is running.
- Send one retry twice: calls for the same song share the running one.
- Send a usage event, or ask for a status, for a frame the lifecycle table drops.
- Pin songs for offline use: a browser cannot.
