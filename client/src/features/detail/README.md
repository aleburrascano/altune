`detail` owns what the track, album and artist detail screens show and let the user do.

## Must not

- Define `detailKeys` here. Settings invalidates the album tracks after a featured backfill, so the keys stay in `@shared/query` until settings can reach them another way.
- Send a retry for an optimistic track id. The server has no such track yet, so the retry would fail and hide the save that is still in flight.
- Count an aborted fetch as a failed one in the health tally. Leaving the screen cancels the fetch, and counting it would make the provider look broken.
- Count a response with a degraded provider status as `ok`. The call succeeded but the content did not, and the tally is how we see providers go down.
