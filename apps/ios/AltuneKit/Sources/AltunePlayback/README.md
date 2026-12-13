`AltunePlayback` owns how the person's music plays: the queue and its order, the transport state machine over a `PlayerEngine`, how fast a track starts (presigned urls, the play-start timing), the saved queue, and the player extras (speed, volume, sleep timer, lyrics).

It is the Swift port of `apps/web/src/features/playback` (which ported `apps/expo/src/features/playback`), with the same server calls. It has no AVFoundation and no UI: the AVPlayer adapter, the Now Playing and remote-command adapter and the screens are in the app target.

- `Core/`: plain values and functions. `PlayQueue` and `SeededShuffle` (the queue rules), `SavedQueueRules`, `AudioURLRules`, `RecoveryBudget`, `PlayStartRules`, `PlaybackRate`, `PlaybackVolume`, `SleepRules`, `LyricsRules`, `InterruptionPolicy`, and the values `QueueTrack`, `PlayerSnapshot`, `NowPlayingSnapshot` and `RemoteCommand`. Imports only `AltuneShared`, `AltuneStrings` and Foundation.
- `Ports/`: what the player needs from outside. `PlayerEngine` is the thin transport (load, play, pause, seek, rate, volume, release; events are plain `EngineEvent` values for state, time, duration, failure, interruption and route change). The servers are `AudioURLServer`, `QueueStateServer`, `LyricsServer`, `AudioRecoveryServer` and `PlayStartSink`. `MonotonicClock` and `Timers` are the time.
- `Shell/`: `PlayerController` is the player (observable; screens draw its `snapshot`). Behind it: `AudioURLBook`, `AudioRecovery`, `QueueSaver`, `SleepTimer` and `PlayStartTracker`. `LyricsModel` is the lyrics screen's model. `PlaybackFeature` makes both.
- `Adapters/`: the only part that knows the generated client (`LivePlayback.servers`), plus `SystemTimers`. `MonotonicClock` and `SystemMonotonicClock` live in `AltuneShared`.

The fakes for the screen tests are in `AltunePlaybackTesting` (`FakePlayerEngine`, the fake servers, `ManualTime`, with `CallLog` and `Gate` from `AltuneTestSupport`). `PlayerEngineContract` is the suite the AVPlayer adapter must pass too.

## The server owns the rules

The queue rules are the JSON cases in `spec/cases/playback`, which the web player and this module both run; the saved-queue rules are `saved-queue.json`; the speeds, sleep timer and lyrics rules are `extras/`. A rule changes in the case file first. Nothing here sorts or matches tracks: the library order and the queue the server saved are used as sent.

## How a track starts

`PlayerController` asks `AudioURLBook` for the track's presigned url (`POST /v1/audio-urls`, one hour). The book holds urls for the tracks on screen (`warm`) and the next track, asks for at most 25 at a time, refreshes five minutes before expiry, and shares one request between callers. The server's `prefetch_enabled: false` stops the early work. The engine is given the url and plays from the first bytes. A track with a preview url plays that url directly.

If the engine fails, the track is loaded once more with a fresh url, from where it stopped (not after a decode failure). A second failure shows `PlayFailure` and, for a library track, asks the server to repair the audio (`POST /v1/tracks/{id}/audio/recover`) within `RecoveryBudget`: two quick attempts per track, then 30 s, 60 s, ... up to ten minutes between attempts, and at most 64 tracks remembered.

## Saved queue

The queue is saved to `PUT /v1/playback/queue-state` 1.5 seconds after it changes, at once when playback pauses, and every 30 seconds while playing; the same content is never sent twice, and a change during a save makes one more save after it. Only library tracks are saved (a preview has no id), and nothing over 10 000 ids. `start()` brings the queue back: the saved current track first, paused where it stopped, then the whole queue once `GET /v1/tracks` says which saved tracks are still there. The person starting something else in between makes the restore give up. Sign-out (`reset()`) abandons a save in flight, so one person's queue is never written under the next.

`source` is a plain optional field of the generated queue-state reply and save request. `QueueSourceMapping` (Adapters) turns it to and from `QueueSource`, and `OpenAPIQueueStateServer` reads and sends it. A source kind the app does not know is dropped by `EnumFallbackMiddleware` (the `dropObject` rule), so the queue still restores with no line. `PlayingFrom` (Core) is the line the full player shows ("Playing from your library", the playlist's name, or "a playlist" when the name is missing; none for a search source), with `playlistID` for the link that opens the playlist. `PlayerSnapshot.playingFrom` and `currentUnavailable` (the server's `current_track_unavailable`) are set when the saved queue is restored. The source stays through shuffle, skip and added songs, and is cleared by `playTracks`, by adding to an empty queue and by `reset`. The flag clears once the current song changes or starts playing.

## Play start

`PlayStartTracker` times each start on the `MonotonicClock`: request to sound (`start_ms`), the url and ready steps, and how long the sound took to move (`progress_ms`), and gives the `play_start` payload to `PlayStartSink`. The sink belongs to the telemetry module; this module only builds the payload. A start that is paused, replaced or failed is dropped, and one with no sound after a minute is `never_started`.

## Interruptions and remote commands

`InterruptionPolicy` decides: another app taking the audio pauses, and the music resumes only if it was playing and the person did not press play or pause in between; headphones pulled out pause and never resume by themselves. `RemoteCommand` (play, pause, toggle, next, previous, seek) maps to the same operations the screens use, with trigger `remote`; a seek is held inside the track. `NowPlayingSnapshot` is what the lock screen shows, made from the snapshot.

## Must not

- Import SwiftUI, AVFoundation or any UI or device framework.
- Decide the order of play anywhere but `PlayQueue`, or draw a shuffle from anything but the seed `newSeed` gives.
- Read `Date` for a duration, or sleep other than through `MonotonicClock` and `Timers`. The wall clock is for server times only (url expiry, the lyrics cache).
- Keep another person's queue, urls or recovery attempts after `reset()`.
- Put the engine's events or wire types in a screen's way: screens read `PlayerSnapshot` and call `PlayerController`.

## What the screens read

`PlayerDisplay.swift` (an extension on `PlayerSnapshot`) says what the center button does (`control`: pause, play, replay, retry or skip), the status label and tone, the mini player's second line, and whether next and previous are available. `Presentation.swift` has the clock text, VoiceOver's position sentence, the lock screen's refresh rule, the seek from the lock screen's scrubber and `EngineFailureRules`, which sorts the AVFoundation error codes. `QueueMenu` is the queue row menu. `AudioSessionSignals` reads the audio session's raw interruption and route numbers. `PlayerController.observe` calls a closure on every changed snapshot (the lock screen and failure reports use it).

The AVPlayer adapter, the Now Playing and remote-command adapter and the screens are in the app target (`apps/ios/Altune/Playback`, `Screens/Player`).

## Not ported yet

Offline pins are `AltuneOffline`'s: `LocalAudioSource` is the one hook, given as `PlaybackFeature(localAudio:)`, and the player asks it before the url book (a file it cannot play is dropped and the track streams). Not here: the streaming fallback when a presigned url cannot be had, and the listen events (`play`, `skip`, `completed`), which come from the shared state machine in `AltuneTelemetry`.
