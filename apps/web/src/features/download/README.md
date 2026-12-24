`download` owns how a person follows the download of a song to its end.

It hides how the server tells what happens to a download. The news comes live, late, twice, out of order or only when asked for. The rest of the app sees rows that are right.

It also runs `GET /v1/events`, the one event stream of the app, and passes the library and playlist frames on.

## Use

```tsx
const downloads = createDownloadsService({
  opener,
  acquisition,
  now,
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
- A retry that is tapped in the library or in the search results comes here too: `src/web` fills their ports with this service. So one song has one retry at a time, its row follows it from the tap, and each refusal has one set of words. Those screens show a wait as it was at the refusal, because only the rows here count it down. Lint refuses a second place that sends the request.
- A retry is `POST /v1/tracks/{trackId}/retry`, not `/reacquire`. That one replaces the audio of a song that already has some, and the server refuses it for a failed song.
- A live start always brings a failed row back, because a retry that timed out here may have started on the server. An old start that comes twice does so too, until its old failure follows, unless it names its attempt.
- The server numbers the attempts of a song: each run, retry, replace and upgrade gets a higher number. News of an older attempt, or of one that already ended here, changes nothing. News of a newer attempt starts an ended row over. An accepted retry waits for the next number, so the old failure can't fail it. News without a number follows the rules from before the number: an older server sends none, and progress steps and the list of running songs carry none yet.
- A song stays `ready` on the server while its audio is replaced. The status says beside it that the replace still runs, so the app does not show it as done and asks again in the next round. The server can say so for a moment after the replace has ended, and the news of that end can be lost.
- A failed song has no timer. It used to leave after four seconds, often before anyone saw it. It stays until its retry starts, its song is deleted or the person dismisses it. A reload forgets it.
- At most 256 failed songs stay, so one failed album of 250 songs fits. One more takes away the one that is longest in the list.
- A dismissed song is remembered as one that ended, so the late answer to its retry and a repeated failure do not bring it back. A live start does, because the song then downloads. A failed replace that is sent twice without a number comes back too, because it looks the same as a new one.
- After a Dismiss the focus goes to the next row, not to its Dismiss button. A second Enter would otherwise dismiss a song the person has not read.
- The open list draws only the songs near the screen, through `@shared/longList`: with a thousand songs, each event would otherwise redraw a thousand rows. A refusal is announced beside the list and not in its row, so it is heard when that row is not drawn.
- A refusal that names a wait is counted down. Each row keeps the time its wait ends, so a tab that slept shows the right number. The service reads a clock that never goes back, or a computer whose clock is set back would show the first number for an hour. A screen reader hears a refusal once, and not each second, because a number that counts would talk over everything else.
- A song that is no longer in the library offers no Retry, because it could never work: `isSongGone` is the one rule. Its words ask to save the song again, and the library and the search are read again, so their Retry goes too. When Retry leaves from under the focus, the focus goes to the row, for the same reason as after a Dismiss.
- A failed replace is not a failed song. Its old audio still plays, so the server would refuse a retry and the row offers none.
- The app asks for the running songs each time the stream opens, or a reload would hide them until their next event. It asks after the first word on the stream, because the server then already listens for this person and no event falls between the two. The answer can be older than a row, so it never moves one back, and it leaves out a song that was deleted while it was being read. A song that failed before the question and is in the answer was retried on another device, so its failure goes. A failure that comes while the answer is on its way stays. A dismissed song stays away. The list names at most 500 songs, so an album of 250 is whole.
- When a list that is not whole arrives, the app compares the server's total with the running rows. While it shows fewer, the open list says that there are more, and the counts end in a plus. That the server lists only some songs is not enough: a song that is queued again keeps its row and leaves the server's list. A server that sends no total gives no line.
- After a list that is not whole, each song that ends makes the app read the list again, one read at a time. The next songs come in, and the line leaves with the first answer that finds every song shown. The reads go on without the line, because a song that ended while the stream was down can still count as running. When a read fails, the next end tries again. This costs about one read for each song above 500: an import of 1,200 songs takes some 700 reads of 67 KB. A list that is whole costs no extra read.
- The line can stay a while though no other song is still to come. These cases are rare, need more than 500 running songs, and are accepted to keep this code small. Each song that ends brings a new read, so the line goes at the latest once 500 songs run.
  - A song that failed here runs again because of another device, and its row still says failed.
  - A list arrives while a failed song waits for the answer to its own retry.
  - A replace has failed, and the server has not settled it yet.
  - A song that finished here is replaced from another device, and its start names no attempt, so it gets no row until its first progress step.
  - The last missing songs start by themselves, and no song ends.
- A read that an end starts can still list the song that ended, so it never clears the failure that came with that end.
- The server sends no artwork with its events, so no row has a cover.
- The stream has no deadline of its own. The server sends a sign of life every 25 seconds, so 60 seconds of silence means the connection is dead.
- Events can also be lost for good: the server says so with a `resync`, the stream comes back with no event to resume from, or a frame is too long, can't be read, breaks its handler, or says that a song started, ended or was deleted without naming the song. Each song that runs then is owed one answer. It is asked about at once, and every 10 seconds after an error or while a replace still runs, until one answer comes. A song that ends is owed nothing. When more events are lost within 10 seconds, the songs and the reload of the library wait for the next round. A server that sends nothing but broken frames would otherwise cost a request for each song, and a reload of every query, for each of them.
- The notice that updates are interrupted waits 3 seconds, because a normal reconnect takes about one.
- `onLibraryFrame` answers whether the library applied the frame itself. If not, `onLibraryChanged` asks for a reload. The app then reloads every query, because search results and the album and artist pages mark saved songs too, not only the library. Lyrics, recent searches and suggestions show no saved song and are reloaded for nothing: this module cannot name the queries of others, and no module says yet which of its queries depend on the library.
- At most six status requests are open at once, as many as a browser opens to one server over HTTP/1.1. A saved album would otherwise send 250. Which song is next is chosen when a place is free. A song that is due again goes behind those that wait, and a song that has just ended goes first, because its usage event waits for the answer. A finish that is reported without the server's timings can come from a question that was dropped because too many waited.
- A frame of a million characters or more is dropped, however the network cuts its text. The longest real one, a playlist of 2,000 songs put in a new order, has about 80,000.
- A screen that breaks when it is told of a change stops nothing here: the store catches its error, so the other screens hear the change, and a retry or a sign-out goes on. The log names only the kind of the error, because its words can hold a song title.
- The server's reason for a failure holds a code and then a detail for us. A person never sees the detail.
- `spec/cases/download/` holds the rules that the Swift app runs too. Change a rule there first.

## Must not

- Keep a second guard for stale events outside `nextLifecycle`.
- Hold state at module level: the rows, the timers and the stream belong to one `DownloadsService`, so sign-out clears them for the next account.
- Let an answer that arrives after sign-out change anything for the next account.
- Let a view import the network layer or touch timers: views get a `DownloadsService`.
- Import another feature: news for the library goes out through `onLibraryChanged` and `onLibraryFrame`.
- Show a failed download as done, or give its row a timer that takes it off the list.
- Send one retry twice: calls for the same song share the running one. Once the song has failed again, a Retry is a new one, and only its own answer counts.
- Send a usage event, or ask for a status, for a frame the lifecycle table drops.
- Pin songs for offline use: a browser cannot.
