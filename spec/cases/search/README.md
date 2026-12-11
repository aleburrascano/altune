Plain JSON cases for the search rules. The web tests (`apps/web/src/features/search/__tests__/`) load them from here by path, and the Swift app runs the same files. Nothing copies them. A rule changes here first, and each platform's test then fails until its code agrees. Write the expected values by hand from the rule, never from the output of the code under test.

## `unreleased-card.json`

The action on an unreleased card, as Expo's unreleased cards have it.

- `state`: `{ name, track: { audioLinks, openUrl, geniusUrl, ownedTrackId, ownedStatus }, artistName, expect }`. `audioLinks` is how many audio links the server sent. A track the library has and can play is `play`. Else a track with an audio link and an artist name is saved: `add`, `saving` (download pending), `failed` (retry) or `unknown` (in the library, status unknown). An audio link with no artist name is `disabled`: it never falls back to a link. A track with no audio link opens its `openUrl` (`open`), else its Genius page (`genius`), else is `disabled`.
- `asResult`: how the card becomes the track that is saved: `{ name, track: { title, bestVersionTitle, identityKey, coverUrl }, artistName, expect: { kind, title, subtitle, album, identityKey, imageUrl, confidence } }`. The best version's title wins over the track's own, the artist is the subtitle, the album is `UNRELEASED`, the kind is `track` and the confidence `medium`.
