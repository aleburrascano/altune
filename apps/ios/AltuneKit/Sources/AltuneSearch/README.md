`AltuneSearch` turns what a person types into music they can open, save, favourite or play.

It also serves the Favourites tab's list and the top match that the library's featuring page opens when nothing in the library features an artist.

It hides the server's search API: its paths, its wire shapes and the fallbacks for values the app does not know stay in the adapters, so a change to them changes no model and no screen.

## Telemetry

`results_shown` differs from the web on one point: the web sends it when half of a row has been in view, while iOS sends it when the first page with results has loaded. The deployment target is iOS 17 and `onScrollVisibilityChange` needs iOS 18, so no row visibility is read.

## Must not

- Decide who owns what. A track is in the library when the server sent `owned_track_id`; an album or artist shows the server's `owned_count`; the library tracks of an album or artist are asked for with `album_key` or `artist_key` set to its `identity_key`. Never compare names: one song has different names on different sources, so a match by name marks the wrong song as owned.
- Sort or filter by text. Sections, order and the top result are the server's; the only client filter is by result kind. The server ranks across every source, and a second order on the phone would differ from the web's.
- Record a search in the recent searches unless the person submitted it or picked a recent search. Typing alone would fill the history with half-typed queries.
- Drop a failure the screen does not show, or report it with the query. It goes to the `failed` signal once, without the query text, because a query is private.
- Send a query the server rejects. `SearchQuery` owns the minimum length and the word and code point caps, and every commit, detail lookup and top match goes through it. A rejected query shows the person an error for a limit they cannot see.

## Not tested

- That a favourites read drops the pending adds it answers (`FavoriteMarks`). A stale add changes no row and no total, because the list shows only an add whose key it holds and has not listed, so the one effect is a set of pending adds that grows over a session. `FavoriteMarks` is internal, and no test can see that set without a new seam.
