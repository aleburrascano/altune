Contracts: `apispec` owns how a `/v1` route declares what it accepts and returns, and the OpenAPI 3.1 document built from those declarations.

## Must not

- Mount a `/v1` route with the chi method: `Build` fails on a route not mounted through a helper, so the document never misses one.
- Let a nil slice reach the wire: the schema says `T[]`, never null, so a mapper returns an empty slice.
- Ship a breaking spec change unlisted: `scripts/api-breaking-changes.sh` (run by `precheck`) fails it unless the exact line is in `services/go-api/oasdiff-allow.txt`, and an allow line the output no longer needs fails too, so delete it once its break is on main.
