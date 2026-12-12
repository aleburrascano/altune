`requestmetrics` measures request latency and outcomes per route, reports latency as a snapshot and flushes outcome counts, with the reject reason of each failure, into `route_outcomes`.

## Must not

- Let a route or a reject reason grow without bound: the outcome ledger caps its rows at 256 routes (the `any authenticated` row is always kept) and 32 reasons per route, and puts the rest under `overflow` and `other`.
- Lose a count when a flush fails: `Flusher` gives a drained count back to the registry, so a retry adds it once.
- Tag `Snapshot` for JSON: `monitoring` maps it to its own wire shape through the `monitoringfromrequestmetrics` bridge.
