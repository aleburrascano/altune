`failure` owns how an HTTP status or a server error code is classified into a kind (`offline`, `timeout`, `unauthorized`, `rate-limited`, `server`, and the rest).

Code never compares a status to a bare number (`status >= 500`, `case 404:`): it asks `kindOfStatus(status)` or `kindOfCode(code)`, or uses a named constant (`HTTP_*`); `apps/web/eslint.config.js` fails the bare forms. `core/apiErrorCodes.generated.ts` is written by `npm run gen:wire` in `apps/web/` from `apps/api/openapi.json`; never edit it by hand.
