# The auth client

The app and the overseer dashboard talk to the auth API over HTTP, under `<AUTH_URL>/auth/v1`. Neither knows what server answers: no client file, folder, identifier, test name or comment names it, and no hosted-auth SDK package is a dependency of `apps/ios` or `apps/dashboard`. `no-restricted-imports` in both `eslint.config.js` files bans that scope outright.

## Where it lives

- `apps/ios/src/shared/auth/adapters/http/`: `authApi.ts` (the nine requests), `authApiWire.ts` (request helper, error mapping, reply parsing), `authApiSession.ts` (stored session, expiry, single-flight refresh and the renewal timer), `authApiEvents.ts` (`onAuthStateChange`), `authApiPkce.ts` (verifier and challenge), `authActions.ts` (the `AuthClient` and `AppAuth` ports callers use), `authClient.ts` (assembly and the per-host session key), `authFetch.ts` (the 10 s deadline), `providerRedirect.web.ts` (full-page redirect on web).
- `apps/dashboard/src/authApi.ts`: the dashboard's own small client (password sign-in, session, refresh, sign-out), with no PKCE because the dashboard has no OAuth.

## The nine requests

| Our call | Request |
| --- | --- |
| password sign-in (client, dashboard) | `POST /token?grant_type=password` |
| sign-up | `POST /signup` |
| password reset email | `POST /recover` |
| change password | `PUT /user` |
| sign out, sign out other sessions | `POST /logout?scope=global`, `local` or `others` |
| Google sign-in start | browser redirect to `GET /authorize?provider=google` with a PKCE challenge |
| auth-link code exchange | `POST /token?grant_type=pkce` |
| email link token | `POST /verify` |
| silent refresh (client, dashboard) | `POST /token?grant_type=refresh_token` |

A failed request becomes an `AuthApiError` carrying `name`, `status` and `code`, the shape `features/account/adapters/http/authErrors.ts` classifies. A network failure, a timeout and an unreadable reply are `AuthRetryableFetchError` (status 0) and `AuthUnknownError`.

## Refresh

Refresh tokens rotate, so one refresh runs at a time (`authApiSession.ts` shares the in-flight call). A refresh the server refuses for good (a 4xx other than 408 and 429) removes the session and announces `SIGNED_OUT`. A 5xx, a 408, a 429 or a network failure keeps the session and tries again 30 seconds later, so a person is not signed out by a bad minute. The renewal timer fires 90 seconds before expiry and reads the stored session first, so a session that sign-out removed is never renewed. A reply is applied only while the stored session still holds the refresh token that was sent, so a sign-out or a newer sign-in that finished during the request is never overwritten.

On web the refresh token is not in the session at all: it travels in an `HttpOnly` cookie, the client sends `X-Session-Mode: cookie` with `credentials: 'same-origin'`, holds the session in memory only and restores it on page load with one refresh that has an empty body, and applies a reply only while the held access token is still the one it sent. A stored session from before the cookie sends its token once and is deleted (see `web-session-storage.md`). Native and the dashboard send neither the header nor credentials.

## Session storage keys

| App | Key |
| --- | --- |
| client | `altune-auth-session-<first label of the auth host>` (and `-code-verifier` beside it while a PKCE flow is open) |
| dashboard | `overseer-auth-session` |

Sessions written before these keys existed sit under the old names. On start the client (mobile and web) reads the old key once when the new one is missing, writes the value under the new key and deletes the old one, so nobody is signed out. The old client stored the code verifier as JSON text with a `/recovery` suffix for a password reset; the move rewrites it to the plain `<verifier>/PASSWORD_RECOVERY` form this client reads, and drops one it cannot parse: `apps/ios/src/shared/auth/adapters/http/legacySessionKeys.ts`, with a test. It is the only file that carries the old names. The dashboard has no move: its operators sign in once more. Remove it once no signed-in client older than this change can exist (the refresh token's 90 day inactivity limit, after the last release that carried it).

## The server

The server is go-api's own `auth` module (`apps/api/auth`), reached through the same `/auth/v1` URL on the page's origin. Its settings are in `apps/api/deploy/auth/` and the deploy skill. No outside server is named anywhere.
