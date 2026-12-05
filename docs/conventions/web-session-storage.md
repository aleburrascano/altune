# Web session storage

The web app keeps the whole GoTrue session, refresh token included, in `localStorage` (`client/src/shared/auth/adapters/storage/authStorage.web.ts`). Native keeps it in the platform secure store (`client/src/shared/auth/adapters/storage/authStorage.ts`, `SecureStore`: the Keychain on iOS, the Keystore on Android). A script that runs on the page can read the web session, so this is an accepted risk, not a safe default. The alternative is a cookie set by a backend-for-frontend (BFF), which keeps the refresh token out of script reach but brings CSRF into scope and needs a server-side session; it is not planned.

## What limits the risk

| Control | Where | What keeps it true |
|---|---|---|
| Strict CSP: `script-src 'self'` plus one inline-script hash, `object-src 'none'`, `frame-ancestors 'none'`, `connect-src` limited to the page's own origin (`'self'`) and the tier's auth origin | `services/go-api/deploy/Caddyfile` (the `Content-Security-Policy` lines of the prod and staging sites) | `scripts/release/web/deploy-web-csp-check.sh` (run by `scripts/release/web/web-build.sh`) fails a web build whose inline script has no hash in the CSP; nothing yet rejects an `unsafe-inline` added by hand, so review holds that line |
| Access token lives one hour | `GOTRUE_JWT_EXP=3600` in `services/go-api/deploy/gotrue/{prod,staging}.env.example`, the templates of each tier's GoTrue env file | review; nothing checks the live value |
| Refresh-token rotation on, 10 s reuse window, so a stolen token that is used after the real one is detected | `GOTRUE_SECURITY_REFRESH_TOKEN_ROTATION_ENABLED` and `GOTRUE_SECURITY_REFRESH_TOKEN_REUSE_INTERVAL` in the same templates | review; nothing checks the live values |
| A session ends after 90 days with no use | `GOTRUE_SESSIONS_INACTIVITY_TIMEOUT=2160h` in the same templates | `services/go-api/deploy/ops/gotrue-check.sh` reads the session limit from the running container |

## What does not limit it

`GOTRUE_SESSIONS_TIMEBOX` is unset in both templates, so a refresh token has no total age cap. A stolen session therefore lasts until the user signs out, the token is rotated by use, or 90 days pass with no use. Setting a time-box is a production auth change, so it is a decision for the owner, not something this page assumes.

## Rules for code

- The session is written only through `authStorage.web.ts`; no other web code reads or writes the session keys.
- No `unsafe-inline` or `unsafe-eval` in `script-src`, and no third-party script origin, because the CSP is the main control.
- A change to storage (a cookie, an in-memory store) updates this page in the same PR.
