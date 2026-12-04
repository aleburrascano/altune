Contracts: `apispec` owns how a `/v1` route declares what it accepts and returns, and the OpenAPI 3.1 document built from those declarations.

## Must not

- Mount a `/v1` route with the chi method: `Build` fails on a route not mounted through a helper, so the document never misses one.
- Let a nil slice reach the wire: the schema says `T[]`, never null, so a mapper returns an empty slice.
- Ship a breaking spec change undeclared: `scripts/check/api-breaking-changes.sh` (run by the check runner) fails it unless a commit of the branch carries an `API-Break: <oasdiff line or id>` trailer for it, and a trailer that names no break fails too, so a trailer cannot go stale.
