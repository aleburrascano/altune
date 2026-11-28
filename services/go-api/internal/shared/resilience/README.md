Infrastructure: `resilience` owns how outbound calls wait, retry and stop: the backoff between attempts, the circuit breaker, the mark that says a request may be sent again, and the error for a request refused for waiting too long.

## Must not

- Leave an admitted circuit call unsettled or settle it twice: call exactly one of `Success`, `Failure` or `Release`, or the breaker miscounts.
