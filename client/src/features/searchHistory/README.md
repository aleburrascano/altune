`searchHistory` owns when the search history is cleared.

## Must not

- Wait for the server before the list empties. The user sees the history gone at once, and a failed clear puts the old list back and refetches it.
- Let a late answer touch the next user's cache. After sign-out a failed clear restores nothing and a finished clear empties nothing, so the guard from `@shared/session` wraps every mutation.
- Refetch after a successful clear. A read already in flight is cancelled instead, so it cannot refill the list.
- Reach discovery or settings. They call the clear through a bridge in `mobile`, which names the action each one logs.
