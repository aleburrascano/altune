Infrastructure: `events` owns the event bus, the event types it carries, the typed payload each type publishes, and the id floor that keeps event ids rising across restarts.

## Must not

- Send an `attempt` of zero, or read a missing one as old news: it is the claim number of the run, which rises with each run, retry, replace and upgrade of a song, and an update without a claim leaves it out.
- Publish an untyped payload from production code: a typed payload names its own event type, and its JSON is the contract deployed clients parse.
