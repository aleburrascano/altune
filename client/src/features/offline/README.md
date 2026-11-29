`offline` owns which tracks are pinned for offline play and kept on the device.

## Must not

- Hold the store, the file store or the index write timer as module-level state: each user session and each test needs its own instance, and sign-out must reach the instance that holds the downloads.
- Import another feature or reach the network outside `adapters/http`: other features see downloads only through a bridge in `mobile`, so each one changes alone.
- Write the pinned files or the index under the cache root: the system may clear the cache, and the user's downloads would vanish.
- Start the download queue, load the index or claim downloads on web: web has no offline downloads, and a stale index there would show tracks that cannot play.
- Serve a pinned file whose recorded audio version differs from the server's: the user would hear audio the server has since replaced, so the track is queued for download again instead.
