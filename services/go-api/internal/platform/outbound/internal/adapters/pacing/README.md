`pacing` owns how fast the backend may call each provider host.

## Must not

- Queue a request past three intervals of its host's rate or past its own deadline: it is refused at once with `resilience.ErrQueueTimeout`, so a burst cannot pile up behind a slow host.
