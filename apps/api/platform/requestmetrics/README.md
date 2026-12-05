`requestmetrics` measures request latency per route and reports it as a snapshot.

## Must not

- Tag `Snapshot` for JSON: `monitoring` maps it to its own wire shape through the `monitoringfromrequestmetrics` bridge.
