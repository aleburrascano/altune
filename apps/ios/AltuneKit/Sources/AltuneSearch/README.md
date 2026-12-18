`AltuneSearch` turns what a person types into music they can open, save, favourite or play.

It also serves the Favourites tab's list and the top match that the library's featuring page opens when nothing in the library features an artist. Ticket #4481 keeps search one module and builds "Find music" and "View an artist's discography" as parts inside it.

It hides the server's search API: its paths, its wire shapes and the fallbacks for values the app does not know stay in the adapters, so a change to them changes no model and no screen. It is the Swift port of `apps/web/src/features/search`; the app target holds the screens, which take plain values and closures from the models here.

## Unknown values from the server

The generated enums are closed, so one value the app does not know would fail the whole reply. `EnumFallbackMiddleware` in `AltuneAPI` replaces it before the client decodes, with the shared rules of `AltuneAPI/EnumRules.swift`. A result kind the app does not know becomes a plain row with no link; a source from an unknown provider is dropped; an unknown download status reads as still downloading, so the page keeps looking for a while.

## Failures

A reply that is not a success becomes a `RequestFailure` from `AltuneShared` in the transport, so no screen reads a status, and each screen's `*.failed(reason:)` string says what to do next. A call the person walked away from shows nothing. A failure the screen does not show, such as a look again that keeps the old rows, goes to the `failed` signal once, which the telemetry wiring reports as a client error with no query text.

## Telemetry

`results_shown` differs from the web on one point: the web sends it when half of a row has been in view, while iOS sends it when the first page with results has loaded. The deployment target is iOS 17 and `onScrollVisibilityChange` needs iOS 18, so no row visibility is read.

## Must not

- Import SwiftUI or any UI or device framework. The screens live in the app target.
- Decide who owns what. A track is in the library when the server sent `owned_track_id`; an album or artist shows the server's `owned_count`; the library tracks of an album or artist are asked for with `album_key` or `artist_key` set to its `identity_key`. Never compare names.
- Sort or filter by text. Sections, order and the top result are the server's; the only client filter is by result kind.
- Record a search in the recent searches unless the person submitted it or picked a recent search. Typing alone would fill the history with half-typed queries.
- Send a query the server rejects. `SearchQuery` owns the minimum length and the word and code point caps, and every commit, detail lookup and top match goes through it.
- Let a save, retry or favourite send twice while the first is in flight, or let one row's failure hide another's.
- Read the clock or sleep other than through `WallClock`, so tests run on a fake clock.
