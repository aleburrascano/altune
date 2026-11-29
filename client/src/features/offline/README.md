`offline` owns which tracks are pinned for offline play and kept on the device.

## Must not

- Write the pinned files or the index under the cache root: the system may clear the cache, and the user's downloads would vanish.
- Start the download queue, load the index or claim downloads on web: web has no offline downloads, and a stale index there would show tracks that cannot play.
- Serve a pinned file whose recorded audio version differs from the server's: the user would hear audio the server has since replaced, so the track is queued for download again instead.
- Let a pinned file or the index outlive the user who pinned it: the next account on the device would see and play the previous user's downloads.
