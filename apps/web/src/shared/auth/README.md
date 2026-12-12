`auth` owns who is signed in on this page, and how that session is started, renewed and ended against `/auth/v1`.

The web client signs in the cookie way, as the Expo web build does today: every request carries `X-Session-Mode: cookie` and `credentials: 'same-origin'`, so the refresh token lives only in an httpOnly cookie and the page holds the access token in memory only. On load the first `getSession()` makes one refresh with an empty body, which the cookie answers. A refresh the server refuses for good, or a sign-out, sets the signed-out mark (`altune-auth-session-<host>-signed-out`, the same key the Expo web build writes) so the next load asks nothing until a sign-in clears it. A failure that may pass (a 5xx, a 429, a timeout, no network) leaves the mark alone and tries again after 30 seconds.

Besides sign-in and sign-out, the port signs up (`/signup`), asks for a reset email (`/recover`), sets a new password (`PUT /user`), ends the other sessions (`/logout?scope=others`), starts a Google sign-in (a full-page redirect to `/authorize`), and spends a link: `exchangeCode` (`/token?grant_type=pkce`) for OAuth and `verifyLink` (`/verify`) for the email links. Each answers with a plain reply carrying a reason, never a thrown error; `signInReasonOf`, `signUpReasonOf`, `updatePasswordReasonOf` and `transientReasonOf` are the only places that read a status or an error code. `createAuthClient` takes `createPkcePair` and `navigate` as optional parts, so a test can pass fixed ones.

`createAuthClient` also takes an optional `SessionObserver` (`ports/sessionObserver.ts`) that hears each restore, refresh and sign-out; it defaults to a no-op and `signOut` takes `beforeLocalEnd` so the caller can send its last events before the local session is dropped. The observer is how `account` turns the session lifecycle into telemetry without this module knowing about it.

`createAuthClient({ origin }, appAuthParts())` builds the `AuthSource` port; `AuthProvider` hands it to the views, and `useSession()` reads it. The wire shapes are the generated ones (`TokenBody`, `TokenRequest`) from `apps/web/src/generated/wire.generated.ts`.

## Must not

- Keep the access token anywhere a script can read it after the page closes: the session is in memory, and storage holds only the signed-out mark. `keep` also removes the old stored session key a build from before the cookie mode may have left.
- Classify an auth error outside `adapters/http`: `signInReasonOf` is the one place that turns a status or an error code into a `SignInFailureReason`.
- Say the credentials are wrong for any failure but `invalid_credentials`.
- Run a second refresh while one is in flight: `refresh` is single-flight, and a reply that arrives after another sign-in is dropped.
- Keep the PKCE verifier anywhere but `AuthStorage` (`<session key>-code-verifier`), or spend it twice: `exchangeCode` removes it once the server has answered, and keeps it only when the network failed, so the same link can be tried again. The verifier and challenge come from Web Crypto in `adapters/crypto/pkce.ts`.
- Choose where an emailed or OAuth link lands in a view: `signUp`, `requestPasswordReset` and `startOAuth` build the `redirect_to` from `AUTH_LANDING_PATH` and the origin, so the pages and the links cannot drift apart.
- Tell a sign-up for a taken address from a new one by anything but the empty identity list the server answers with.
- Not ported yet: the one-time move of a session an older build stored in `localStorage`.
