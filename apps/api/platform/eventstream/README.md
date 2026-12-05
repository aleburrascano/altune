`eventstream` carries bus events to each user's live event stream, with replay.

## Must not

- Publish events or decide what an event means: it forwards what `shared/events` holds, so a new event needs no change here.
