# The GoTrue client library (`@supabase/supabase-js`)

Auth is our self-hosted GoTrue (image `supabase/auth:v2.199.0`, `services/go-api/deploy/compose.gotrue.yml`) behind `https://altune.app/auth/v1` and `https://staging.altune.app/auth/v1`. Two Supabase-named pieces are kept on purpose, because they are the open-source GoTrue server and its client library, not the hosted service:

- the server image `supabase/auth`;
- the JS client `@supabase/supabase-js`, in `client/package.json` and `apps/dashboard/package.json`.

## Where the library may be imported

One file per app imports it, and every other file goes through that file:

- `client/src/shared/auth/adapters/gotrue/sdk.ts`, enforced by a `no-restricted-imports` rule in `client/eslint.config.js`;
- `apps/dashboard/src/gotrue/sdk.ts`, enforced by `apps/dashboard/eslint.config.js`.

Replacing the library is then a change to those two files and the adapter beside them.

## Names that are kept because users hold them

- The client session key `sb-<first host label>-auth-token`, derived in `authClient.ts`. Renaming it signs every user out.
- The dashboard session key, kept as `persistedSessionStorageKey` in `apps/dashboard/src/auth.ts`.

## What a replacement would take (measured 2026-12-04)

GoTrue REST calls our code reaches through the library, all under `<AUTH_URL>/auth/v1`:

| Our call | Library method | Request |
| --- | --- | --- |
| password sign-in (client, dashboard) | `signInWithPassword` | `POST /token?grant_type=password` |
| sign-up | `signUp` | `POST /signup` |
| password reset email | `resetPasswordForEmail` | `POST /recover` |
| change password | `updateUser` | `PUT /user` |
| sign out other sessions, sign out | `signOut` | `POST /logout?scope=others` or `local` |
| Google sign-in start | `signInWithOAuth` | browser redirect to `GET /authorize?provider=google` plus a PKCE challenge |
| auth-link code exchange | `exchangeCodeForSession` | `POST /token?grant_type=pkce` |
| email link token | `verifyOtp` | `POST /verify` |
| silent refresh (client, dashboard, overseer) | internal | `POST /token?grant_type=refresh_token` |

That is 9 requests. The library's `GoTrueClient.ts` is 6,770 lines and 41 request sites, and we use about a tenth of it. Our own adapter code on top of it is 146 lines in `client/src/shared/auth/adapters/gotrue/` before this change (`authActions.ts` 52, `authClient.ts` 55, `authFetch.ts` 39).

A fetch-based client has to own what the library does around those requests:

| Part | Estimate (lines) |
| --- | --- |
| request helper, deadline, error mapping to the `code`/`status`/`name` shape our `authErrors.ts` reads | 60 |
| the 9 requests | 80 |
| session persistence in our `AuthStorage`, expiry check | 60 |
| single-flight refresh and the auto-refresh timer (refresh tokens rotate, 10 s reuse window) | 70 |
| PKCE verifier and challenge, code exchange | 50 |
| `onAuthStateChange` emitter and events (`INITIAL_SESSION`, `SIGNED_IN`, `SIGNED_OUT`, `TOKEN_REFRESHED`, `PASSWORD_RECOVERY`, `USER_UPDATED`) | 40 |
| OAuth URL builder | 20 |

About 380 lines of code and about as many of tests. The line counts of the library and of our adapter are measured. The table of parts is an estimate, not a measurement. The risks are refresh-token rotation races and token storage on three platforms, which the library has already been through. The overseer already holds a small hand-written refresh client for the `refresh_token` grant (`internal/overseer/internal/adapters/goapi/refreshing_token.go`).

## The server image

`supabase/auth` stays as long as we run GoTrue. Another build of GoTrue would be a different server, not a rename.
