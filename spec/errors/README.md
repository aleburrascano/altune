`spec/errors/codes.json` is the one list of error codes the server answers with, and what each means.

## Shape

- `kinds`: each kind has the HTTP `status` it is sent with, and `retryable`: true when the same request, unchanged, can succeed later (after a wait, or once the session is renewed). A code takes both from its kind; a code that needs another status needs a new kind.
- `namespaces`: each namespace has the `owner` folder: the module that decides which codes the namespace holds and what they mean. It is informational and limits nothing, because a namespace is a wire spelling, not the list of who returns a code (that is `returnedBy`). A code with a dot takes its namespace from its prefix; a code without one (`internal`, the `account` codes) names it in `namespace`.
- `legacyPrefixes`: old prefix to current namespace. The catalog lists current names only; the server still answers old apps with the old spelling until #4234 deletes this table.
- `codes`: in the order the server lists them in `openapi.json`. `surface` is `problem` (the `/v1` and `/observe` RFC 9457 `code`, with its `title`, and the `go` identifier) or `auth` (the `/auth/v1` `error_code`, a GoTrue wire value that is recorded here and never renamed). `go` is the Go identifier: `Code...` for a problem code, `Kind...` for an auth code.
- `returnedBy` lists the modules that return the code or declare it in a route's error list, each a folder (`apps/api/library`, `apps/api/platform/auth`, `apps/api/shared/httpserver`). It is a declared contract held both ways by `scripts/check/error-catalog.mjs`: every module whose non-generated, non-test Go uses the code's identifier is listed, and every listed module uses it. Any mention counts, so a comparison or a route's error declaration is listed too, except that a `Kind...` name counts only inside `apps/api/auth` or in a file that imports it, since another module may have a `Kind` of its own with the same name; a file directly in `apps/api/platform` or `apps/api/shared`, outside a module folder, cannot use a code. Renaming a code to give it one owner is an API break, so a code that two modules return lists both. Returning a code from a new module means adding it here, in the same change.
- `meaning` is engineering text for logs and for whoever writes the user-facing text. The user-facing text is not here.

## Generated

`node scripts/spec/genspec.mjs` writes `apps/api/shared/apierror/codes.generated.go`, `apps/api/shared/httpserver/kind_status.generated.go`, `apps/api/auth/internal/domain/kinds.generated.go`, `apps/api/auth/internal/adapters/handler/kind_status.generated.go`, `apps/web/src/shared/failure/core/apiErrorCodes.generated.ts` and `apps/ios/AltuneKit/Sources/AltuneShared/ApiErrorCode.generated.swift` (the `ApiErrorCode` and `AuthErrorCode` enums); `--check` fails when one differs. An auth `Kind` is a struct with an unexported field, so no code outside the `domain` package can make one from a string; the `Kind` enum of the spec is declared in the auth handler's `dto.go`, and a test fails when it differs from the catalog. `apps/api/openapi.json` stays generated from Go.

`scripts/check/error-catalog.mjs` holds the code to the catalog: every code's Go identifier is used outside generated and test files by exactly the modules its `returnedBy` lists, the openapi `Problem.code` enum is the catalog's problem spellings in the catalog's order, and no web or iOS source holds a dotted code as a string literal, compares a plain code to a value whose name contains `code`, or (iOS only) switches on one with `case "…"` (a code is named by `API_ERROR` or `AUTH_ERROR` on web, and by an `ApiErrorCode` or `AuthErrorCode` case on iOS).

`ErrorCodeKinds` is in the OpenAPI document for released app builds; web and iOS do not read it.

## Must not

- Edit a `*.generated.*` file by hand: change this file and run `genspec.mjs`.
- Give a code its own status or retryable: the kind owns both.
- Put user-facing wording here.
