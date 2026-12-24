Plain JSON cases for how a download is followed. They are the one source of the rules: the web tests that load them through `apps/web/src/features/download/__tests__/sharedCases.ts` and the Swift tests (`apps/ios/AltuneKit/Tests/AltuneDownloadTests`) load them from here by path. Nothing copies them. A rule changes here first, and each platform's test then fails until its code agrees. Write the expected values by hand from the rule, never from the output of the code under test.

## `frames.json`

`{ "cases": [...] }`, each `{ name, buffer, chunk, lastEventId, expect: { blocks, remainder, lastEventId } }`. Parse `chunk` after `buffer` with the last event id given. A block is `{ kind: "frame", frame: { id, event, data } }` or `{ kind: "malformed", id, event, length }` (`length` counts UTF-16 units of the joined data lines). `remainder` is what is held back for the next chunk.

## `lifecycle.json`

`{ cases }`, each `{ name, state?, events | generate, expect }`. `state` is `{ entries, statuses }` (empty when absent). Apply `events` in order; `generate` is `{ type, prefix, count }` and makes `count` events of that type for tracks `prefix0` upward. `expect` holds one of:

- `{ dropped: true }`: the last event is stale and changes nothing;
- `{ state, commands }`: the state after the last event, and the timer commands it returned (`start` with `timer` and `ms`, `stop`, `stopAll`);
- `{ statusCount, statusesInclude, statusesAbsent }`: only for the bound on remembered statuses;
- `{ entryCount, entriesInclude, entriesAbsent }`: only for the bound on failed entries. `entriesInclude` maps a track to its phase.

`listedCases` holds what the list of running songs (`GET /v1/downloads`) does to the rows: each `{ name, state, failedWhenAsked, listed, expect }`. `failedWhenAsked` names the tracks whose failure was shown when the app asked for the list and has not changed since. `listed` is the list, each `{ trackId, phase, title, artist }`. `expect` holds `{ dropped: true }` when nothing changes, or `{ state }`. The list can be older than the rows. So it adds a new song, moves a running one forward but never back, and fills in the names it lacks. A failure leaves only when `failedWhenAsked` names it.

`attemptCases` holds what the attempt number adds: each `{ name, events, expect: { phase } }`. Apply `events` to an empty state; each may carry `attempt`, the number of the attempt that the server names. `phase` is the phase of `t1` after the last event, or `none` when it is not listed. The rule: news of an older attempt changes nothing, and news of an attempt that already ended changes nothing. News of a newer attempt shows an ended song running again. News without an attempt, from a server that sends none, follows `cases`. An accepted retry (`retried`) waits for the next number.

The phase `retrying` is a failed entry whose retry waits for the server. `retrySent` starts it, `retried` (accepted) or `retryRefused` ends it, and a reply that finds any other phase is dropped. It counts as settled, not running, and a person sees it as failed.

A `started` always brings a `failed` or `retrying` entry back to `finding`, also when its status is `ready` after a failed replace. Any other `started` for a `ready` track is dropped, and so is a `progressed` for a `failed` entry.

A `failed` entry has no timer. It leaves when its retry starts, when its track is deleted, or when the person removes it: `dismissed` takes away one `failed` or `retrying` entry, and `failedCleared` takes away every `failed` one. At most 256 entries are `failed`: one more takes away the one that is longest in the list, never a running or a `retrying` one. The status stays, so a late reply or a repeated failure does not bring the entry back, and a `started` does.

## `refusal.json`

`{ cases }`, each `{ name, refusal, events, offersRetry }`. A song has failed and its retry got `refusal`. Apply `events`, then `offersRetry` says whether its row offers Retry. `not-found` means the song is no longer in the library, so a new retry could never work: the row keeps its Dismiss and says to save the song again. A new failure clears the refusal, so Retry is offered as usual. A failed replace never offers Retry. Every refusal has a case.

## `refusal-codes.json`

`cases` rows `{ name, code, kind, refusal }`: which refusal an answer to a retry means. A known `code` decides, else the `kind` of the answer does. `words` rows `{ refusal, words }`: what a person reads. Every refusal has words.

## `error-reason.json`

`{ cases }`, each `{ name, sent, reason, words }`: `sent` is the reason as the server sends it, with or without a detail after `: `, and `null` when it sends none. `reason` is what it is read as, and `words` is what a person reads.

## `status-shown.json`

`{ cases }`, each `{ name, shown, expected, matches }`: whether the phase a row shows (`null` when there is no row) agrees with the `expected` one the server reported. A row further than the server agrees, and a failure agrees only with a failure.

## `signals.json`

`{ cases }`, each `{ name, frame, expect: { recognised, lifecycle, libraryChanged } }`: what one frame means. `lifecycle` is a lifecycle event or `null`.

- `lostCases`: each `{ name, frame, expect: { isLost } }`. A start, an end or a deletion that names no song is lost news: the app asks the server again, as after a `resync`. A progress frame without a song is ignored, because the next one brings the step again.
- `attemptCases`: each `{ name, attempt, expect }`: the attempt an app reads from a frame or a status, or `null`.
- `statusCases`: each `{ name, answer, expect: { status } }`: what `GET /v1/tracks/{id}/status` means. A `ready` song whose replace still runs (`is_running`) is `replacing`: not finished, and the app asks again. The server can still say so for a moment after the replace ended, so this answer never settles the question.

## Not on iOS yet

The lists `attemptCases`, `lostCases` and `statusCases` wait for the iOS part of #4544.

## `bar-display.json`

`{ cases }`, each `{ name, entries, expect }`. `entries` is the live entries in order, each `{ trackId, phase, title }` (no artist). `expect` is `{ phase, activeIndex, heading, label }`: the aggregate phase of the bar, the filled segment (3 when everything settled), the heading and the phase label. `partCases` has the same shape, for a list that shows only some of the running songs.

## `stream.json`

`reconnectDelay` rows `{ attempt, minimumMs, random, expectMs }` and `retryAfter` rows `{ header, nowMs, expectMs }`. The silence limit (60 s) and the reconnect fallback are in the Swift and web shell tests, which run on a manual clock.
