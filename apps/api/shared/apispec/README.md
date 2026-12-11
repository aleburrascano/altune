Contracts: `apispec` owns how a `/v1`, `/observe` or `/auth/v1` route declares what it accepts and returns, and the OpenAPI 3.1 document built from those declarations.

## Must not

- Mount a `/v1` route with the chi method: `Build` fails on a route not mounted through a helper, so the document never misses one.
- Let a nil slice reach the wire: the schema says `T[]`, never null, so a mapper returns an empty slice.
- Treat a response enum as closed: it may grow, and a value is never reused or renamed, so a client reads an unknown value as a safe fallback.
- Leave a route without `Auth`, `Rate` or, on a non-GET, `Write`: `Build` fails it, so `security`, `x-rate-limit` and `x-idempotency` in the document never go missing. `WriteKey` needs `IdempotencyKey`, and `WriteOnce` marks a call whose repeat is not safe: it issues or consumes a credential, sends mail or appends a record with no dedupe key; `WriteNoop` marks a non-GET that changes no state, and the replay test fails it if it does.
- Leave an operation without a 503: `Build` adds `service.unavailable` to any operation that declares no 503 of its own, and `scripts/check/api-contract.sh` fails the spec otherwise.
- Ship a breaking spec change undeclared: `scripts/check/api-breaking-changes.sh` (run by the check runner) fails it unless a commit of the branch carries an `API-Break: <oasdiff line or id>` trailer for it, and a trailer that names no break fails too, so a trailer cannot go stale.
