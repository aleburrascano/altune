`leader` decides which backend instance is the leader.

## Must not

- Name a database driver: the lock store comes in through `New`, so the election runs over any store.
