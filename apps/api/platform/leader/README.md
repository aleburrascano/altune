`leader` decides which backend instance is the leader.

It hides the election protocol: when to check the held lock, how long a won lock settles before the term starts, when the jobs of a term are cancelled, and when Shutdown gives the lock back. The lock store is a port, so the protocol does not depend on the database.

## Must not

- Start a term sooner than 2.5 intervals after the lock is won: the old leader needs up to 2 intervals to notice its session died, so its jobs must be cancelled before new ones start.
- Give the lock back while the election loop still runs: a check in flight may still use the session, so Shutdown keeps the lock and warns `leader.release_skipped` when the loop does not stop within 2s. The lock frees when the process exits.
