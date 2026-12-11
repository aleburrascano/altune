`outbound` decides which outbound addresses the backend may dial, and how a request is sent, paced and retried.

## Must not

- Name a feature or shape a call for one provider: that belongs in the provider's adapter, and only what two modules share lives here.
- Retry a failure class a layer above already retries: the egress transport takes transport errors, 429 and 5xx, the YouTube Music adapter an auth challenge, the Deezer client its quota code, so attempts never multiply.
- State a policy the client does not enforce: `NewClient` takes an `outbound.Policy` whose three fields are all required (a zero field fails at startup), and builds what it states. `RetryByTransport` keeps a transport that already retries or adds the retry layer; `RetryNone` on a transport that retries is refused, so attempts never multiply. `BreakerByClient` adds one circuit breaker for the client's single service (a client that reaches many hosts states `BreakerNone`). Retries and breakers a caller owns are the caller's, and the client states `RetryNone` and `BreakerNone`.
