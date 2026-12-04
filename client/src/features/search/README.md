`search` owns how a search query becomes the results and suggestions the Discover screen shows, when the search history is cleared, and what the track, album and artist detail screens show and let the user do.

## Must not

- Draw unreleased hits in the discover part itself. The detail part owns how a hit looks, and `mobile` hands the view in through `DiscoveryProvider`.
- Keep the query or the input text anywhere but the search state store. It has to survive a trip to a detail screen and clear on sign-out.
- Record a search in the history unless the user submitted it or picked a suggestion. Typing alone would fill the history with half-typed queries.
- Send a query the server rejects. `core/searchPaging.ts` owns the minimum length, the character cap and the word cap, and every commit path goes through it.
- Define `detailKeys` here. Settings invalidates the album tracks after a featured backfill, so the keys stay in `@shared/query` until settings can reach them another way.
- Send a retry for an optimistic track id. The server has no such track yet, so the retry would fail and hide the save that is still in flight.
- Count an aborted fetch as a failed one in the health tally. Leaving the screen cancels the fetch, and counting it would make the provider look broken.
- Count a response with a degraded provider status as `ok`. The call succeeded but the content did not, and the tally is how we see providers go down.
- Wait for the server before the history list empties. The user sees the history gone at once, and a failed clear puts the old list back and refetches it.
- Let a late answer touch the next user's cache. After sign-out a failed clear restores nothing and a finished clear empties nothing, so the guard from `@shared/session` wraps every mutation.
- Refetch after a successful clear. A read already in flight is cancelled instead, so it cannot refill the list.
- Reach settings, download, library or playback. They meet it through a bridge in `mobile` (`settingsToSearch` for the clear, `searchToLibrary` for the playlist sheet, `searchToDownload` for retries), which names the action each one logs.
