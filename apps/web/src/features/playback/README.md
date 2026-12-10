`playback` owns what plays, in what order, and how fast it starts: the queue (play now, play next, add to queue, reorder, shuffle, repeat), the one audio element, the mini player and the now-playing view, keyboard shortcuts, the Media Session, the saved queue, and the `play_start` telemetry.

The web port of the Expo player. The queue is a plain model over string keys (`core/queue.ts`); its rules are the JSON cases in `packages/test-cases/playback/`, which `__tests__/queue.test.ts` loads by path and which the Swift client runs too. The shuffle is seeded (mulberry32, then a Fisher-Yates swap loop) so both clients agree; the README there defines it. `src/web` builds the player at mount, before anyone taps, and gives `search` and `library` a `PlaybackPort` over it.

## Fast start

- The audio element and player state exist from app start; the audio-url book connects the storage host early (`<link rel=preconnect>`).
- `urlBook` holds presigned urls (`POST /v1/audio-urls`, one hour) for the tracks on screen (`warm`) and for the next track, and refreshes them five minutes before they expire. The server's `prefetch_enabled` switch turns the early work off.
- Playback sets `<audio src>` to the presigned url, so the first bytes (m4a with the index first) start the sound; nothing waits for the whole file.
- Once a track is playing, it and the next one are filled into Cache Storage (`altune-audio-v1`) from the authenticated API stream `/v1/tracks/{id}/audio`, not the presigned url, because the page's CSP `connect-src` does not allow fetching the storage host. The cap is the smaller of 200 MB and 10% of `navigator.storage.estimate().quota`; the least recently used tracks go first; a quota error frees half and retries once. A cached track plays from a blob url with no network. A cached copy that fails to play is skipped and the track streams instead.
- `play_start` carries the #4242 fields plus `cache_hit` and `url_prefetched`.

## Must not

- Import the network layer from a view. `PlayerProvider` hands views the `Player`; `src/web` builds it.
- Put wire shapes anywhere but `adapters/http/playbackDecode.ts`: an unknown repeat mode falls back to `off`, an unplayable saved track is dropped.
- Wait for a whole file before playing, unless the bytes are going into the cache.
- Fetch a presigned storage url from script. Only the audio element reads it.
- Keep another user's audio: sign out clears the queue, the url book and the cache bucket.
- Compare the JSON cases by hand. Change a queue rule by changing the case first, in `packages/test-cases/playback/`.
- Not built: gapless playback, an offline pin, queue buttons on search rows.

## Player extras

The now-playing dialog carries the Expo player's extras, in memory only (like Expo, nothing is saved across a reload):

- Lyrics: `GET /v1/discovery/lyrics` through `LyricsPort`, cached a day by react-query. Synced lines follow the position and seek when pressed; plain text, credits, loading, empty and error (with a retry) states. The line rules are `core/lyrics.ts`.
- Playback speed (0.75 to 2) is set on the audio element and as its default, so it survives the next track. The Media Session position state reports it.
- Sleep timer (15, 30, 45, 60 minutes): `shell/sleepTimer.ts` over a `Timers` port; it wakes whenever the minutes left change, then pauses and turns itself off. Sign out clears it.
- Volume is the audio element's volume, 0 to 1. Sign out puts speed and volume back to 1x and full, as it clears the sleep timer.
- The Media Session reports metadata with artwork, playback state, position, duration and speed (at most once a second), clears them when nothing is queued, and answers play, pause, previous, next and seek.

The speed list, sleep lengths, active-line rule, lyrics view choice and minutes-left rules are the JSON cases in `packages/test-cases/playback/extras/`, read by `__tests__/lyrics.test.ts`, `rate.test.ts` and `sleepTimer.test.ts`.
