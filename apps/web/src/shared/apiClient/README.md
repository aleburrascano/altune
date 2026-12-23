`apiClient` owns how a feature calls the API with the signed-in person's token, what a failed call is called, and how an untyped reply becomes typed values.

`createApiClient({ baseUrl }, { fetch, accessToken, newCorrelationId })` builds the `ApiClient` port: `get(path, query, signal, correlationId)` and `send(method, path, body, headers, correlationId)` (a `POST`, `PUT`, `PATCH` or `DELETE`, with optional extra headers such as `Idempotency-Key`) return the reply as `unknown`, or throw an `ApiError` (the server refused), a `NetworkFailure` (no answer, or too late) or a `ContractError` (the reply is not JSON). The root hands it the page's `fetch` and a reader of the access token held by `@shared/auth`, so this module never imports the auth adapters.

`get` and `send` are built on `call({ method, path, ... })`, which a caller uses directly for what they do not offer: `keepalive`, and `access: 'open'`, which sends no token, for the `/v1/public/...` routes only. The 15-second bound covers a `call` until its whole reply, or its refusal, has been read.

`request({ method, path, signal, ... })` is the one way to the API for a reply that is meant to run long: the event stream, a whole audio file. It adds the same token, correlation id and failure mapping, and hands back the `Response` whatever its status, so the caller reads its body and headers (`Retry-After`) itself; `refusalOfReply(response)` turns a refused one into the same `ApiError` that `call` throws. It has no 15-second bound, so the type requires the caller's `signal`, which ends both the request and the reading of its body. Only this module sets the `Authorization` header (`local/one-home-per-effect`, `credentials`; `@shared/auth` signs its own calls to the auth server).

Every call carries `X-Correlation-ID`: the id of the journey that makes it when the caller passes `correlationId`, else a fresh one from `newCorrelationId`, so a call that times out still has an id the client can log. `route('/v1/tracks/{trackId}/retry', { trackId })` (`core/route.ts`) is how an adapter names a path: the literal must be a path of the generated OpenAPI types, each `{name}` needs a value, and the value is escaped. The feature catalog finds a web route by that literal.

`core/decode.ts` is the one place a reply is checked: each decoder returns a typed value or throws a `ContractError` that names the field, so no adapter casts a reply. The error classes and `failureKindOf(error)` live in `@shared/failure`, so a screen can word a failure without importing this module.

## Must not

- Send a call without an id, or write a path as a plain string: name it with `route`.
- Send a request with no token, except an `access: 'open'` one to a public route: a missing session is a 401 `ApiError` before any request leaves the page.
- Let a call run without a deadline: a `call` is bounded by `startDeadline` and a `request` by the caller's required `signal`, and a caller's abort is passed through untouched so it is never counted as a failure.
- Let a module build its own `Authorization` header or call the page's `fetch` for the API: it calls `call` or `request`.
- Cast or trust a reply: a feature decodes it through `core/decode.ts`.
- Compare a status to a bare number: ask `failureKindOf`.
