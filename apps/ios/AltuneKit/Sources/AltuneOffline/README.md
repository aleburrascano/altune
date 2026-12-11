`AltuneOffline` owns which tracks are pinned for offline play and kept on the device: the pin index, the files, the download worker, the wipe when a person signs out, and the audio source that lets the player play a pinned track from disk.

It is the Swift port of `apps/expo/src/features/offline` (offline downloads are iOS only; the web has none). The app target holds the controls and the settings card (PR A7); they take the observable `OfflineService`.

- `Core/`: plain values and functions: `OfflineLimits`, `StorageRules`, `RetrySchedule`, `AttemptFailure` (what a failed try is called, and whether another try can cure it), `VersionRule`, `PinnedNames`, `PinnedEntry` and the index codec. Imports only `AltuneShared`, `AltuneStrings` and Foundation.
- `Core/OfflineCopy.swift`: the words and numbers the screens show, as plain values the Expo app's copy is pinned to: the glyph and menu item of each pin state (`SavedStatusDisplay`), what a group of tracks offers (`OfflineEligibility`), the alerts (`OfflineAlert`), the downloads row and the remove-all texts (`DownloadStats`) and `ByteSize`. The user-facing word is "download" (as in Expo), never "pin".
- `Ports/`: `FileStore` (two levels, plain names only, synchronous), `AudioDownloader` (one url into the store) and `PinnedAudioURLs` (signed urls).
- `Shell/`: `OfflineService` (observable; pin, unpin, sign in, sign out, reconcile, `localURL`), `DownloadWorker` (the queue), and the small `PinnedFiles` and `PinIndexStore` over the file store.
- `Adapters/`: `DiskFileStore` (the real files), `URLSessionAudioDownloader` and `BookedAudioURLs` (the player's `AudioURLBook` as the url source).

The fakes and `FileStoreContract` are in `AltuneOfflineTesting`. The contract is the suite every `FileStore` must pass; the in-memory fake and `DiskFileStore` both run it.

## Rules

The numbers (cap on pinned bytes 8 GiB, free-space reserve 512 MiB, three tries, retry wait, the failure classes, the file names, the index reading, the version rule) are the JSON cases in `Tests/AltuneOfflineTests/Cases` (a resource of the test target, read with `Bundle.module`). They are not in `spec/cases`, which holds only what both clients run; the web has no offline downloads. Write the expected values by hand from the rule, never from the output of the code. `limits.json` has the default limits and the storage-full rows; `retry.json` the retry waits (retry `n` waits half of `base * 2^(n-1)` plus a random share of the other half, the exponent stopping at 30, `random` held to 0...1) and how each failure is classed and whether it is retried; `names.json` the file names and ids; `index.json` how a saved index is read and the version rule. There is no eviction: a full store refuses new pins and never removes one by itself. Downloads run two at a time (Expo ran one).

- A pin is `queued`, `downloading`, `ready` (with its file, the server's audio version and its size) or `failed`. A failed pin is pinned again by pinning it.
- A try asks the url book for a signed url, downloads to `<id>.<ext>.tmp`, and renames it only when the file is whole. A failure a later try can cure (no network, timeout, a server error, an expired link) is tried again after half of `2 s * 2^(n-1)` plus a random share of the other half, up to three tries in all; an expired link is forgotten first so a fresh one is asked for.
- A file recorded at one audio version is not played once the server names another (`localURL(for:expectedVersion:)`, and `repinIfPinned` when the server says the audio was replaced).
- The player does not pass a version to `localURL(for:)` yet, so playback does not check staleness; the app calls `repinIfPinned` when the server's `audio_replaced` event arrives (as Expo does).
- The app opens the pins again with `reconcile()`: files with no pin and half files are removed, a pin with no file is dropped, a whole file makes its pin ready, and what was waiting is queued again.

## The player

`OfflineService` is a `LocalAudioSource` (a port in `AltunePlayback`). The app passes it as `PlaybackFeature(localAudio:)`; the player then plays a ready pin from its file, and streams everything else. A file the engine cannot play is removed, its pin fails, and the track streams from the same spot without asking the server to repair anything.

## Whose files they are

The index names its owner. `signIn(userID:)` keeps the pins only when the owner is that person; any other state (another owner, no index, an index that cannot be read) wipes the files first. `signOut()` stops the downloads, deletes every file and the index, and says `partial` if a file would not delete. Such a file is in no index, so it never plays, and the next sign-in removes it. Nothing plays from disk while nobody is signed in.

## Where the files live

`DiskFileStore.applicationSupport()` keeps them under Application Support, which the system does not clear to free space, and excludes the folder from backup (the audio can be downloaded again). The pinned audio is in `offline-audio`, the index in `offline`.

## Must not

- Import SwiftUI or any UI framework, or reach the generated client: urls come through `PinnedAudioURLs`.
- Put a file where a name that is not one plain path component could reach it (`FileStore` refuses such names).
- Log or store a signed url: its query is a credential.
- Play or keep a file for someone other than the person it was pinned for.
