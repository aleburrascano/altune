`pacing` owns how fast the backend may call each provider host.

## Must not

- Queue a request past three intervals of its host's rate or past its own deadline: it is refused at once with `resilience.ErrQueueTimeout`, so a burst cannot pile up behind a slow host.
- Make a background-lane request wait: it is refused with `ErrNoSpareCapacity` unless the host's bucket is full, so background work never queues ahead of a live search and never takes a token a live request has been using. The patient lane (the capture job's, which makes several requests in a row) waits for the bucket to refill to full before each request, never longer than its deadline, and takes the same one token only when the bucket is full.
- Let a background-lane request go to a host that refused us (403 or 429, a 503 from MusicBrainz, or a refusal an adapter reports with `Refusals.Report` after finding it in a 200 body) until a live request to that host succeeds again: the lane is refused with `ErrBackgroundHalted` and the request is never retried, so background work cannot push a host that is already limiting us into blocking the address live searches use.
