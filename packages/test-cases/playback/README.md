Plain JSON cases for the play queue rules. These files are the one source of the rules: the web player's tests (`apps/web`, `features/playback/__tests__/queue.test.ts`) load them from here by path, and the Swift app runs the same files. Nothing copies them. A rule changes here first, and each platform's test then fails until its code agrees.

## Files

`shuffle.json`, `navigation.json`, `reorder.json`, `remove.json` and `insert.json` (and `saved-queue.json`, below). Each is `{ "cases": [...] }`, and a case is:

```
{ "name": "...", "state": {...}, "op": "skipNext", "args": {...}, "expect": { "state": {...}, "play": "c" } }
```

Run `op` on `state` with `args`. The result must equal `expect.state` exactly. A step op (`advance`, `skipNext`, `skipPrevious`, `jump`) also returns the key to play, or `null` when nothing plays, and `expect.play` holds it. Other ops have no `play`.

## Saved queue

`saved-queue.json` is not a queue-op file (the queue test skips it); `savedQueue.test.ts` on the web and the Swift `SavedQueueCasesTests` run it. It has two lists.

`toSave` (`state`, `entries`, `positionMs`, `expect`): the queue as `PUT /v1/playback/queue-state` is sent. `entries` maps each key to the track's library id, or to `null` for a preview, which has no id; a key missing from `entries` is treated like a preview. Previews and unknown keys are left out of both orders, and `currentIndex` counts only the saved tracks before the playing one (`0` when the playing track is not saved). A negative position saves as `0`. `expect` is `null` when no saved track is left. (More than 10 000 ids also saves nothing; each client tests that on its own, as 10 001 keys do not belong in a JSON file.) The source is always `null`.

`restored` (`saved`, `available`, `expect`): the queue rebuilt from what the server kept, limited to the ids in `available`. `expect` is `null` when none is left. Otherwise `state` has the kept ids in order, and `positionMs` is the saved position when the playing track survived and `0` when it did not. `current` is the occurrence (by rank) of the saved playing key, or the saved index held inside the kept queue when that track is gone. The list order is trusted only when `shuffled` is true and it holds exactly the kept ids; otherwise `natural` equals `order` and `shuffled` is `false`.

## Player extras

`extras/lyrics.json` and `extras/sleep-timer.json` are not queue cases (the queue test reads only the files above). `lyrics.json` holds `activeLine` (the line being sung for a position; a `null` position is not a number) and `view` (which lyrics view shows). `sleep-timer.json` holds the speeds and sleep lengths every client offers (`options`), `minutesLeft` (a partial minute counts as a whole one, never below 0) and `nextCheckMs` (how long until the minutes left next change, or until the end when that is sooner). The web client's `__tests__/lyrics.test.ts`, `rate.test.ts` and `sleepTimer.test.ts` run them.

## State

| Field      | Meaning                                                                                |
| ---------- | -------------------------------------------------------------------------------------- |
| `order`    | the keys in play order. A key is a string that names a track; the same key may repeat. |
| `natural`  | the same keys in list order, which is what unshuffling restores.                       |
| `current`  | the position in `order` that is playing, or `-1` when `order` is empty.                |
| `repeat`   | `off`, `all` or `one`.                                                                 |
| `shuffled` | whether `order` was shuffled.                                                          |

`natural` holds the same keys as `order`, in any order. While `shuffled` is `false`, `natural` equals `order`: every op that changes `order` changes `natural` the same way. A position that is not an integer inside `order` is out of range.

## Occurrence rank

A key may repeat, so a position is told apart by its rank: the number of equal keys before it in `order`. The track at `order[i]` has rank `r` when `order[0..i)` holds `r` copies of the key. To find the same track in `natural`, take the key's occurrence with the same rank (counting from 0). When `natural` holds fewer copies than `r + 1`, take its last copy.

## Ops

- `load` (`keys`, `start`): `order` and `natural` become `keys`, `current` becomes `start` limited to `0..len-1` (`-1` for no keys), `shuffled` becomes `false`. `repeat` stays.
- `shuffle` (`seed`): with an empty `order`, only `shuffled` becomes `true`. Otherwise the playing track moves to the front, the other keys are shuffled with the algorithm below, `current` becomes `0` and `shuffled` becomes `true`. `natural` stays.
- `unshuffle`: `order` becomes a copy of `natural`, `current` becomes the position in `natural` of the playing track (by occurrence rank), `shuffled` becomes `false`. An empty queue only clears the flag.
- `skipNext`: on an empty queue, nothing plays. When `current + 1` is inside `order`, move there. Otherwise, with `repeat` `all`, wrap to `0`. Otherwise nothing plays and the state is unchanged. `repeat` `one` does not stop a skip.
- `advance` (a track ended on its own): with `repeat` `one` and a non-empty queue, play `order[current]` again and change nothing. Otherwise it is `skipNext`.
- `skipPrevious`: on an empty queue, nothing plays. When `current > 0`, move back one. Otherwise, with `repeat` `all`, wrap to the last position. Otherwise stay at `0` and play `order[0]` again. The app's "restart the track when more than 3 seconds have played" is not a queue rule and is not in these files.
- `jump` (`index`): an `index` inside `order` becomes `current` and that key plays. Any other `index` changes nothing and nothing plays.
- `move` (`from`, `to`): both must be inside `order`, and different, or nothing changes. Remove the key at `from`, insert it at `to`. `current` follows its track: it becomes `to` when `from == current`, one less when `from < current <= to`, one more when `to <= current < from`, and stays otherwise. While not shuffled, `natural` becomes the new `order`; while shuffled it stays.
- `remove` (`index`): an `index` outside `order` changes nothing. Otherwise drop that position from `order`. While not shuffled, `natural` becomes the new `order`; while shuffled, drop from `natural` the key's occurrence with the same rank. `current` is one less when `index < current`, stays when `index > current`, and when `index == current` it stays the same number (now the next track) limited to the new last position. An empty result has `current` `-1`.
- `playNext` (`key`): insert `key` at `current + 1` in `order` (at `0` when empty). While not shuffled `natural` becomes the new `order`. While shuffled, insert it in `natural` right after the playing track's occurrence (by rank), or at `0` when empty. `current` stays, and becomes `0` when the queue was empty.
- `enqueue` (`key`): append `key` to `order` and to `natural`. `current` becomes `0` when the queue was empty.

## Seeded shuffle

Shuffle must give the same order on every platform for the same seed, so it uses one generator and one swap loop, both on 32-bit unsigned integers.

`seed` is an unsigned 32-bit integer. The generator is mulberry32, with `state = seed`. Each draw:

```
state = (state + 0x6D2B79F5) mod 2^32
t = state
t = (t xor (t >> 15)) * (t or 1)          mod 2^32
t = (t + ((t xor (t >> 7)) * (t or 61)))  mod 2^32, then xor the old t
out = t xor (t >> 14)                      unsigned 32-bit
```

`>>` is a logical shift right on the unsigned value. The two products keep only the low 32 bits. In the third line, "xor the old t" means: compute the sum modulo 2^32 from the `t` of line two, then xor that sum with the same `t` of line two. The first outputs for seed `0` are `1144304738`, `1416247`, `958946056`, and for seed `42` they are `2581720956`, `1925393290`, `3661312704`.

The shuffled keys are the `order` without the playing position, in their order. For `i` from `n - 1` down to `1` (with `n` the number of keys), draw `out` and set `j = floor(out * (i + 1) / 2^32)` (integer arithmetic on 64 bits; no floating point), then swap the keys at `i` and `j`. The result follows the playing key in the new `order`.

## Adding a case

Write `state`, `op`, `args` and the `expect` by hand from the rules above, not by running an implementation: a case copied from the output of the code it tests proves nothing. For a shuffle, compute the expected order with an independent implementation of the algorithm (a few lines with 64-bit integers) and check the first draws against the numbers above.
