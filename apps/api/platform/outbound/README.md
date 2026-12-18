`outbound` is the one way the backend calls a service over HTTP, under one policy per provider host.

The policy is the decision it hides: each host's rate, burst and queue, which answers mean a host refused us, when a request is sent again, and which addresses may be dialled. A provider that changes its limits is a change here only.

## Must not

- Name a feature or shape a call for one provider: that belongs in the provider's adapter, and only what two modules share lives here.
- Retry a failure class a layer above already retries: the egress transport takes transport errors, 429 and 5xx, the YouTube Music adapter an auth challenge, the Deezer client its quota code, so attempts never multiply.
- Mark a request safe to send twice for its caller: a POST is retried only when the caller's context carries `resilience.MarkRetrySafe`, so a one-use exchange such as an OAuth code is sent once.
- State a policy the client does not enforce: `NewClient` takes an `outbound.Policy` whose three fields are all required (a zero field fails at startup). `RetryByTransport` keeps a transport that already retries or adds the retry layer; `RetryNone` on a transport that retries is refused. `BreakerByClient` adds one breaker for the client's single service; a client that reaches many hosts states `BreakerNone`, and a client whose caller owns its retries and breakers states `RetryNone` and `BreakerNone`.
- Put a query in an error or a log: keys and search text travel in it, so errors name the host and path only.

Reviewed against vault faf369e with design, testing, behaviour, server, data-access.
