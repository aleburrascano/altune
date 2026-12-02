`library` owns how the saved library and its playlists are listed, sorted and edited.

## Must not

- Define the query keys that other modules or server events use: they invalidate the library's lists, so the keys stay in `@shared/query` until each owner can reach them another way.
- Report a failed delete when the track is already gone (`not-found` or `catalog.audio_orphaned`): the person wanted it gone, so the failure alert would put a deleted track back in the list.
- Word a failed re-acquire of a missing track as a retryable failure: the track no longer exists, so a retry can never work. The library drops it from its caches and says it is no longer there.
