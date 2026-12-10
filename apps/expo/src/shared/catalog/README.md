`catalog` owns what a track, a playlist, a discovery result and an unreleased track look like to the app, what a playable track and its playback state look like, and which ids are valid.

## What the client never derives

- Whether two names are the same track, album or artist: every track, album and artist result, and every library album and artist group, carries an `identity_key` from the server's one normaliser. Compare two `identity_key`s, never fold or compare names. `normalizeForCompare` is gone.
- Which library tracks belong to an album or an artist: ask `GET /v1/tracks` with `album_key` or `artist_key` set to the entity's `identity_key`, and show what comes back. The albums of an artist come from `GET /v1/library/albums?artist_key=`. The server decides the match, so a differently spelled name still finds its tracks.
- Whether the library owns a track: `owned_track_id` on the track result. `extras.owned_count` on album and artist results is the server's count, for display only.
- How a list is ordered: ask for it (`sort=recent|az` on playlists, the library lenses) and show the order that comes back. The one `sort` the lint allows is an arrow comparator that subtracts two numbers; TypeScript rejects subtracting strings, so it cannot order by name.
- A cache key built from names, such as `${title}|${subtitle}`, cannot be linted. `useDetailEnrichments` builds one only because the enrichment request itself is addressed by title and subtitle; the key repeats the request, it does not decide identity. Do not add another.
