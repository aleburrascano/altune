`retry` owns when an outbound request is tried again and how long it waits first.

## Must not

- Retry a request that is unsafe to send twice (anything but GET, HEAD, OPTIONS, TRACE, PUT, DELETE or a context marked with `resilience.MarkRetrySafe`), or a retry could send an email or a webhook twice.
- Skip `pacing` on an attempt, or a retry could break a provider's rate limit.
