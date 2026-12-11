`outbound` decides which outbound addresses the backend may dial, and how a request is sent, paced and retried.

## Must not

- Name a feature or shape a call for one provider: that belongs in the provider's adapter, and only what two modules share lives here.
- Retry a failure class a layer above already retries: the egress transport takes transport errors, 429 and 5xx, the YouTube Music adapter an auth challenge, the Deezer client its quota code, so attempts never multiply.
- Build a client that leaves its timeout, retry mode or breaker mode unstated: `NewClient` takes an `outbound.Policy` whose three fields are all required, so each client says who retries (`RetryNone`, `RetryByTransport`, `RetryByCaller`) and whether a breaker guards it (`BreakerNone`, `BreakerByCaller`), and a zero field fails at startup.
