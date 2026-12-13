`playback` owns what plays, in what order, and how fast it starts: the queue (play now, play next, add to queue, reorder, shuffle, repeat), the one audio element, the player bar and the now playing panel (and whether the panel is open), keyboard shortcuts, the Media Session, the saved queue, and the `play_start` telemetry.

The web port of the Expo player. The queue is a plain model over string keys (`core/queue.ts`); its rules are the JSON cases in `spec/cases/playback/`, which `__tests__/queue.test.ts` loads by path and which the Swift client runs too. The shuffle is seeded (mulberry32, then a Fisher-Yates swap loop) so both clients agree; the README there defines it. `src/web` builds the player at mount, before anyone taps, and gives `search` and `library` a `PlaybackPort` over it.

## Fast start

- The audio element and player state exist from app start; the audio-url book connects the storage host early (`<link rel=preconnect>`).
- `urlBook` holds presigned urls (`POST /v1/audio-urls`, one hour) for the tracks on screen (`warm`) and for the next track, and refreshes them five minutes before they expire. The server's `prefetch_enabled` switch turns the early work off.
- Playback sets `<audio src>` to the presigned url, so the first bytes (m4a with the index first) start the sound; nothing waits for the whole file.
- Once a track is playing, it and the next one are filled into Cache Storage (`altune-audio-v1`) from the authenticated API stream `/v1/tracks/{id}/audio`, not the presigned url, because the page's CSP `connect-src` does not allow fetching the storage host. The cap is the smaller of 200 MB and 10% of `navigator.storage.estimate().quota`; the least recently used tracks go first; a quota error frees half and retries once. A cached track plays from a blob url with no network. A cached copy that fails to play is skipped and the track streams instead.
- `play_start` carries the #4242 fields plus `cache_hit` and `url_prefetched`.
- When a refetched presigned url carries a new `version` for the track that is playing, the player reloads it at the same position (without spending the source's one retry). This is a web decision: iOS only checks the version of a kept offline file.

## Must not

- Import the network layer from a view. `PlayerProvider` hands views the `Player`; `src/web` builds it.
- Put wire shapes anywhere but `adapters/http/playbackDecode.ts`: an unknown repeat mode falls back to `off`, an unplayable saved track is dropped.
- Wait for a whole file before playing, unless the bytes are going into the cache.
- Fetch a presigned storage url from script. Only the audio element reads it.
- Keep another user's audio: sign out clears the queue, the url book and the cache bucket.
- Compare the JSON cases by hand. Change a queue rule by changing the case first, in `spec/cases/playback/`.
- Not built: gapless playback, an offline pin, queue buttons on search rows.

## Player bar and now playing panel

The door gives `src/web` four pieces that the frame places: `PlayerPanelProvider` (owns whether the panel is open, its tab, `queue` or `lyrics`, and whether the player options dialog is open; it starts open only on a screen wider than 1180px, and closes after a navigation on a narrower one. It reads the screen width through an injectable `media` dep, the browser's `matchMedia` by default, so a test drives both modes), `PlayerBar` (the strip along the bottom at every width, and the compact floating player on a phone by CSS: the song, shuffle, previous, play, next, repeat, the seek bar, the speed button that opens player options, the Lyrics and Queue toggles, volume; it also mounts the keyboard shortcuts and the screen views, and shows the failure notice only while the panel is closed), `PlayerOptionsDialog` (the options dialog, placed outside the bar so it stays usable while the bar is inert) and `NowPlayingPanel` (an `aside`: art, title, the artist as a link to a search for them, the failure notice, the tabs Up next and Lyrics, and the shortcut list; Escape from inside it closes it, and the CSS makes it a drawer at 1180px and below and full screen at 760px and below). Above 1180px the panel is a non-modal column. At 1180px and below it covers the page, so it takes focus when it opens, gives focus back to its opener when it closes, and `usePanelCover()` (`'none'`, `'drawer'` or `'full'`) tells the frame to make what it covers `inert`: the rail, the page and the tab bar for a drawer, and the player bar too when the panel is full screen. `usePlayerPanelOpen()` tells the frame whether the panel takes its column. The panel links the artist to `searchPath` from `@shared/routes` because the player holds no library identity keys, and shows no album for the same reason. Every control goes through `ActionButton` with its `player-ui.*`, `queue.item.*` or `rate-sleep-volume.*` action. A bar button that closes the open panel records `player-ui.player.close`, not an open; the `q` shortcut only opens (or switches to) Up next, as before. The panel records the screen views `queue` (Up next), `player` (Lyrics) and `player_options`.

## Player extras

The panel and the options dialog carry the Expo player's extras, in memory only (like Expo, nothing is saved across a reload):

- Lyrics: `GET /v1/discovery/lyrics` through `LyricsPort`, cached a day by react-query. Synced lines follow the position and seek when pressed; plain text, credits, loading, empty and error (with a retry) states. The line rules are `core/lyrics.ts`.
- Playback speed (0.75 to 2) is set on the audio element and as its default, so it survives the next track. The Media Session position state reports it.
- Sleep timer (15, 30, 45, 60 minutes): `shell/sleepTimer.ts` over a `Timers` port; it wakes whenever the minutes left change, then pauses and turns itself off. Sign out clears it.
- Volume is the audio element's volume, 0 to 1. Sign out puts speed and volume back to 1x and full, as it clears the sleep timer.
- The Media Session reports metadata with artwork, playback state, position, duration and speed (at most once a second), clears them when nothing is queued, and answers play, pause, previous, next and seek.

The speed list, sleep lengths, active-line rule, lyrics view choice and minutes-left rules are the JSON cases in `spec/cases/playback/extras/`, read by `__tests__/lyrics.test.ts`, `rate.test.ts` and `sleepTimer.test.ts`.
