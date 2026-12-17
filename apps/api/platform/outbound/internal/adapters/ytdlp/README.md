`ytdlp` is the one way the backend runs yt-dlp for metadata.

## Must not

- Return lines from cut-off output: a truncated JSON line would read as a partial track, so truncated output is an error.
