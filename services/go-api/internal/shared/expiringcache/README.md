Infrastructure: `expiringcache` owns the one in-process memo: a keyed, bounded store whose entries expire after a fixed time.

## Must not

- Serve as a cache of record: it has no single-flight and no invalidation, so a caller that needs them wraps it.
