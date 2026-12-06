`apiClient` owns how a feature calls the API with the signed-in person's token, what a failed call is called, and how an untyped reply becomes typed values.

`createApiClient({ baseUrl }, { fetch, accessToken })` builds the `ApiClient` port: `get(path, query, signal)` and `send(method, path, body, headers)` (a `POST`, `PUT`, `PATCH` or `DELETE`, with optional extra headers such as `Idempotency-Key`) return the reply as `unknown`, or throw an `ApiError` (the server refused), a `NetworkFailure` (no answer, or too late) or a `ContractError` (the reply is not JSON). The root hands it the page's `fetch` and a reader of the access token held by `@shared/auth`, so this module never imports the auth adapters.

`core/decode.ts` is the one place a reply is checked: each decoder returns a typed value or throws a `ContractError` that names the field, so no adapter casts a reply. The error classes and `failureKindOf(error)` live in `@shared/failure`, so a screen can word a failure without importing this module.

## Must not

- Send a request with no token: a missing session is a 401 `ApiError` before any request leaves the page.
- Let a call run without a deadline: every request is bounded by `startDeadline`, and a caller's abort is passed through untouched so it is never counted as a failure.
- Cast or trust a reply: a feature decodes it through `core/decode.ts`.
- Compare a status to a bare number: ask `failureKindOf`.
