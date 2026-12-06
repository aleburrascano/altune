# Web session storage

The web app does not hold its refresh token. The auth server (`apps/api/auth`) keeps it in an `HttpOnly` cookie that page script cannot read. Native keeps its session, refresh token included, in the platform secure store (`apps/ios/src/shared/auth/adapters/storage/authStorage.ts`, `SecureStore`: the Keychain on iOS, the Keystore on Android), and the operator dashboard keeps its own body-based session; neither changes.

## How it works

| Part | Behaviour |
|---|---|
| Opt-in | The web client sends `X-Session-Mode: cookie` on every auth request. A request without it gets today's body flow, so installed apps (v2.2.6) and the dashboard are unaffected. |
| Server, on a grant | Password, PKCE exchange, refresh, signup with auto-confirm and email-link verify answer with `Set-Cookie: __Secure-refresh=<token>; Path=/auth/v1; Max-Age=<session inactivity timeout>; HttpOnly; Secure; SameSite=Strict`, host-only (no `Domain`), and leave `refresh_token` out of the JSON. |
| Server, on refresh | A `refresh_token` in the body wins. With none, the cookie is read, but only when the request also carries `X-Session-Mode` and its `Origin`, if it has one, is the request's own host; either failure is a 400 that rotates nothing. |
| Server, on logout | A request with the header must have no `Origin` or its own; then scope `global` or `local` clears the cookie, whether or not the access token still verifies. Scope `others` leaves it. A request from another origin is refused and leaves the cookie. |
| Client | Sends `credentials: 'same-origin'` to the page's own origin (`cookieOrigin.web.ts`). It holds the access token, expiry and user in memory only, and restores them on each page load with one refresh that has an empty body. |
| Release order | Release the server before the web client, and do not roll the server back to a version without this change while the web client is live. A cookie-mode client drops a `refresh_token` that arrives in a body and deletes the old storage key after the move, so against a server that does not set the cookie every web user is signed out on the next reload. |
| Dev builds | `__DEV__` web builds keep the body flow, because a dev server on `localhost` is not on the auth server's site and a cookie could not travel. |

The cookie value is a refresh token and nothing else; it is rotated by every refresh like the body token was, with the same reuse window.

## CSRF

A cookie that the browser attaches by itself needs a CSRF defence. Three layers, on the refresh request and on logout:

1. `SameSite=Strict`: the browser sends the cookie only from the same site.
2. A custom request header (`X-Session-Mode`) is required for any cookie-authenticated refresh. A cross-site page cannot add a custom header without a CORS preflight, and the server's CORS answer is `Access-Control-Allow-Origin: *`, which a browser refuses for a request that carries credentials, so the cross-site request is never sent.
3. An `Origin` check (`requireOwnOrigin` in `cookie.go`): when the request carries `Origin`, its host must equal the request's `Host`, else the request is refused. `Origin: null` is refused. A request with no `Origin` passes, because a browser sends it on every cross-origin `POST` and the check exists to catch those; native never sends the header and never reaches the check.

Source: OWASP Cross-Site Request Forgery Prevention Cheat Sheet, "Employing Custom Request Headers for AJAX/API" and "SameSite (Cookie Attribute)" (<https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html>). It calls SameSite defence in depth, not a replacement, and warns that a permissive CORS policy for a hostile origin weakens the header. So the CORS answer of `apps/api/auth/internal/adapters/handler/routes.go` must never start echoing an origin together with `Access-Control-Allow-Credentials`. The other endpoints authenticate with the bearer access token, which a browser does not attach by itself, so they need no CSRF check; logout carries the Origin check only because it clears the cookie.

## Moving a session from before the cookie

A web user signed in before this change has a refresh token in `localStorage`. On the first `getSession` the client reads that stored session, sends its token once in the body (with the header), and the server answers with the cookie. The client then holds the new session in memory and deletes the localStorage key. If that request fails for a moment (5xx, 408, 429, network), the person stays signed in, the old session is held in memory and the key stays for the next try; if the server refuses the token for good, the key is deleted and the person is signed out, as before. `readSession(..., 'keep-if-present')` in `authApiWire.ts`, `restoreOnce` and `moveStoredToken` in `authApiSession.ts` are the only code that handles the old shape. Remove them once no signed-in web session older than this change can exist (90 days after the release).

## What the client keeps

No session is written to web storage. The access token, its expiry and the user live in memory (`memoryHolder` in `authApiSession.ts`). Every page load, and every tab, restores the session with one cookie refresh, and a visitor with no cookie costs one refused request that the client reads as signed out, not as an error. That cost is accepted: script injected into the page can then read at most a one-hour access token from memory of that tab, and cannot persist it or renew it. Each refresh rotates the cookie, so tabs opened together can race; the server answers a refresh that presents an already-rotated token with the session's active child token (`replayed` in `service/refresh.go`), so a lost reply or a second tab is safe.

The one thing kept in storage is a non-secret mark, `<session key>-signed-out`. Script cannot delete an `HttpOnly` cookie, so when a sign-out request fails (network down, a 502 while the server restarts) the cookie survives, and without the mark the next lookup or page load would refresh from it and sign the person back in. The client sets the mark whenever it ends the local session (sign-out, cleanup after a failed sign-out, a refusal of the session) and when the server refuses a visitor with no cookie, so an anonymous visitor does not send a refresh on every lookup. Only a real grant clears it (sign-in, PKCE exchange, email-link verify, signup), not a renewal. The client reads it on every session lookup: while it is set, no tab refreshes from the cookie, and a tab that still holds a session in memory ends it at its next lookup, so a sign-out in one tab signs out the others at once, as the old storage-backed session did.

## What limits the risk

| Control | Where | What keeps it true |
|---|---|---|
| Refresh token is unreadable to script | `HttpOnly` cookie, set by `apps/api/auth/internal/adapters/handler/cookie.go` | `cookie_contract_test.go`, `authApiSession.test.ts` |
| Strict CSP: `script-src 'self'` plus one inline-script hash, `object-src 'none'`, `frame-ancestors 'none'`, `connect-src` limited to the page's own origin and the tier's auth origin | `apps/api/deploy/Caddyfile` | `scripts/release/web/deploy-web-csp-check.sh` fails a web build whose inline script has no hash; nothing rejects an `unsafe-inline` added by hand, so review holds that line |
| Access token lives one hour | `AUTH_JWT_EXP=1h` in `apps/api/deploy/auth/{prod,staging}.env.example` | review; nothing checks the live value |
| Refresh tokens rotate on every use, with a 10 s reuse window | `AUTH_REFRESH_REUSE_INTERVAL=10s` in the same templates | review; nothing checks the live value |
| A session ends after 90 days with no use; the cookie `Max-Age` is this same value | `AUTH_SESSION_INACTIVITY_TIMEOUT=2160h` in the same templates | review; nothing checks the live value. If the setting is 0 the cookie has no `Max-Age` and ends with the browser session |

## What does not limit it

`AUTH_SESSION_TIMEBOX` is unset in both templates, so a refresh token has no total age cap. A session that is used at least every 90 days never ends by age. The cookie hides the token from script, but a stolen device or a stolen cookie still lasts until sign-out. Setting a time-box is a production auth change and is the owner's decision. A value of `2160h` (90 days) would bound the session to the same length as the inactivity limit, at the price of a sign-in every 90 days for even a daily user; a longer figure such as `4320h` (180 days) is the softer choice.

## Rules for code

- The refresh token reaches web code in no response body and no storage key, and the web session reaches no storage key at all. `readSession` in cookie mode drops the token, `keep` writes only to memory and deletes the old key.
- Every web auth request carries `X-Session-Mode: cookie` and `credentials: 'same-origin'`, and goes to the page's own origin, so the host-only cookie belongs to the host the person is on (`altune.app`, `staging.altune.app` and the old aliases each hold their own).
- The session is held only by the session keeper (`authApiSession.ts`); no other web code reads or writes the session keys. `authStorage.web.ts` keeps serving the PKCE verifier and the one-time move of an old session.
- No `unsafe-inline` or `unsafe-eval` in `script-src`, and no third-party script origin, because the CSP is still the control against script that rides the cookie.
- A change to storage updates this page in the same PR.
