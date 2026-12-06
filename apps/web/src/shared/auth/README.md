`auth` owns who is signed in on this page, and how that session is started, renewed and ended against `/auth/v1`.

The web client signs in the cookie way, as the Expo web build does today: every request carries `X-Session-Mode: cookie` and `credentials: 'same-origin'`, so the refresh token lives only in an httpOnly cookie and the page holds the access token in memory only. On load the first `getSession()` makes one refresh with an empty body, which the cookie answers. A refresh the server refuses for good, or a sign-out, sets the signed-out mark (`altune-auth-session-<host>-signed-out`, the same key the Expo web build writes) so the next load asks nothing until a sign-in clears it. A failure that may pass (a 5xx, a 429, a timeout, no network) leaves the mark alone and tries again after 30 seconds.

`createAuthClient({ origin }, appAuthParts())` builds the `AuthSource` port; `AuthProvider` hands it to the views, and `useSession()` reads it. The wire shapes are the generated ones (`TokenBody`, `TokenRequest`) from `apps/web/src/generated/wire.generated.ts`.

## Must not

- Keep the access token anywhere a script can read it after the page closes: the session is in memory, and storage holds only the signed-out mark. `keep` also removes the old stored session key a build from before the cookie mode may have left.
- Classify an auth error outside `adapters/http`: `signInReasonOf` is the one place that turns a status or an error code into a `SignInFailureReason`.
- Say the credentials are wrong for any failure but `invalid_credentials`.
- Run a second refresh while one is in flight: `refresh` is single-flight, and a reply that arrives after another sign-in is dropped.
- Not ported yet: sign-up, password reset, the OAuth redirect and the one-time move of a session an older build stored in `localStorage`.
