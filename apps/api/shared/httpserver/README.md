Infrastructure: `httpserver` owns how HTTP requests are limited, logged, recovered and answered with errors.

## Must not

- Let a handler pick a status or write an error itself: `HandleServiceError` is the one error writer, and it logs each failure once.
- Map a busy or unreachable database to 503 in a repository, a service or a handler: `HandleServiceError` answers any `database.IsTransient` error 503 with the code `UnavailableAs` gave the module's routes (`service.unavailable` when none did), so a route that forgets cannot answer 500. `TestWire_EveryRouteThatReaches...` probes every operation of the spec against an unreachable database.
- Let a handler read a body, query value or path parameter itself: `DecodeJSON`, `QueryInt`, `QueryString`, `PathID` and `URLParam` are the one door, so input is bounded and parsed at the boundary (`apps/api/_rules/boundary.rules`).
- Parse a numeric query parameter any other way than `QueryInt` with the bounds its `minimum` and `maximum` tags declare: a handler never calls `strconv` (`apps/api/_rules/queryparse.rules`), and `scripts/check/api-contract.sh` fails a numeric query parameter without both bounds.
