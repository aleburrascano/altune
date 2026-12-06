`failure` owns how an HTTP status or a server error code is classified into a kind (`offline`, `timeout`, `unauthorized`, `rate-limited`, `server`, and the rest), and the errors a call to the API throws.

Code never compares a status to a bare number (`status >= 500`, `case 404:`): it asks `kindOfStatus(status)` or `kindOfCode(code)`, or uses a named constant (`HTTP_*`); `apps/web/eslint.config.js` fails the bare forms. `core/apiErrorCodes.generated.ts` is written by `npm run gen:wire` in `apps/web/` from `apps/api/openapi.json`; never edit it by hand.

`ApiError` (the server refused a call), `NetworkFailure` (no answer, or too late) and `ContractError` (a reply that does not have the shape the client reads) are thrown by `@shared/apiClient`, and `failureKindOf(error)` turns any of them into a kind, so a screen can word a failure without importing the network layer. `isAbort(error)` tells a cancelled call from a failed one.
