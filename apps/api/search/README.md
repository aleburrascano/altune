`search` finds music on YouTube Music, fills each find, artist page and album page with the facts its store holds, and keeps a person's search history, favourites and search events.

Find (`GET /v1/search`): the handler parses `q` once into a `find.Query`; the find asks YouTube Music once, `join`s the answer, `recall`s what the store holds for each item under `SEARCH_STORE_READ_TIMEOUT` (a failed or slow read answers YouTube-only), builds the `slate`, `remember`s the items without a fresh link in `search_store_wanted` under `SEARCH_STORE_WRITE_TIMEOUT`, marks the songs the listener saved as owned and records `search_performed` with its search id. The download and library bridges read the same find through `Tracks` as the system user, which records no `search_performed` and marks nothing owned.

Store: the leader's switchable `search store fill` job (`SEARCH_STORE_FILL_INTERVAL`) links YouTube artists and albums from the local MusicBrainz mirror (the `mb_*` tables, loaded by `api search-catalog-load` and kept current by the `search catalog feed` job when `MUSICBRAINZ_TOKEN` is set), and makes at most one outside call a tick on the background lane of the pacer: MusicBrainz, ListenBrainz, the Cover Art Archive or Apple. `core/store.Decide` links only on the same plain title and lead artist, and the same length (tracks) or release type (albums).

Pages: the artist page (`GET /v1/search/artists/{channel}`) and the album page (`GET /v1/search/albums/{album}`) read YouTube Music and the store; the unreleased pages (`GET /v1/search/artists/{channel}/unreleased`, `GET /v1/search/unreleased`) read only what the `search unreleased build` job saved, and never call out.

History, favourites and events (`/v1/search/history`, `/v1/search/favorites`, `POST /v1/search/events`): each has one store. The history clear and the deleted-identity sweep erase that person's search text and events, and with them the training records of those searches, in one statement or transaction.

## Must not

- Hand `download` a copy of a result's fields: it produces the shared `music.RecordingIdentity`, whole, so a field `search` knows is never dropped at a bridge.
- Write a table that `apps/api/scripts/lintarch/retiring.txt` names: it is kept only so the release before this one can be switched back to, and is dropped once that release is gone (#4481).
