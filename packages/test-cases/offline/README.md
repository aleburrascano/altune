Plain JSON cases for the rules of offline downloads. The Swift tests (`apps/ios/AltuneKit/Tests/AltuneOfflineTests/SharedCasesTests.swift`) load them from here by path. Offline downloads are iOS only (the Expo web build had none), so there is no web consumer; the values are the Expo app's (`apps/expo/src/features/offline`) unless said below. A rule changes here first, and the test then fails until the code agrees. Write the expected values by hand from the rule, never from the output of the code under test.

There is no eviction rule: as in the Expo app, a full store refuses new pins and never removes a pin by itself.

## `limits.json`

`standard`: the default limits (cap on pinned bytes, free-space reserve, tries, retry base, download timeout). `maxConcurrentDownloads` is new on iOS (Expo downloads one at a time). `storageFull`: rows `{ name, pinnedBytes, freeBytes, full }`. A store is full at the cap or above, or below the reserve; unknown free space (`null`) is not full.

## `retry.json`

`delays`: rows `{ name, retry, random, expectMs }` with `baseMs`. Retry `n` waits half of `baseMs * 2^(n-1)` plus `random` of the other half, rounded; the exponent stops at 30. `random` outside 0 to 1 counts as the nearest end (new on iOS). `requestFailures` and `downloadFailures`: rows `{ failure, class, retryable }`, what each failure of asking for the url or of the transfer is called, and whether a later try can cure it. `requestFailures` are `offline`, `timedOut`, `cancelled`, `unreadableReply` and `refused:<kind>`; `downloadFailures` are `transport`, `timedOut`, `cancelled`, `diskFull`, `ioFailure` and `status:<code>`.

## `names.json`

`safeIds` (ids that may name a file, as `id` or `idRepeat`), `fileNames` (the file name for a track and signed url), `trackIdOfFile` (which track a finished file belongs to) and `unfinished` (which names are half-downloaded files).

## `index.json`

`narrow`: rows `{ name, document | raw, expect }`, reading the saved pin index. `expect` is `{ readable: false }`, or `{ readable, owner, statuses, dropped }`: the pins that are kept with their status, and how many malformed entries were left out. `stale`: rows `{ kept, expected, stale }`, whether a file downloaded at version `kept` is old when the server says `expected` (a missing or empty expected version is never stale).
