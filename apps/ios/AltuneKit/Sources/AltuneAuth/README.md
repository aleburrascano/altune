`AltuneAuth` owns who is signed in on this device, and how that session is stored, renewed and ended.

It ports the native (body) flow of `apps/expo/src/shared/auth`: password sign-in, one shared refresh, renewal 90 seconds before the access token expires, and a retry 30 seconds after a refresh the server could not answer.

- `Core/`: the rules and their types, as plain values and functions (`Session`, `AuthFailure`, `RenewalSchedule`, `SignInDraft`). It imports only `AltuneShared`, `AltuneStrings` and Foundation.
- `Ports/`: what the service needs from outside, named for the need: `SessionStore` (where the session is kept) and `AuthServer` (what the server answers). The Keychain adapter of `SessionStore` lives in the app target.
- `Shell/`: `AuthService` connects the core to the ports. It is the only owner of the session: the store holds it, the service decides when it is fresh, renewed or ended.
- `Adapters/`: the only part that knows the generated client (`AltuneAPI`). `OpenAPIAuthServer` turns responses and transport errors into `Session` or `AuthFailure`.

It also ports the account flows of `apps/expo/src/features/account` and `apps/web/src/features/account`: sign-up, password reset (`requestPasswordReset`), choosing a new password (`updatePassword`, then the other sessions end), Google sign-in with PKCE (`googleSignInURL`, then the link that comes back), and the `verify` links of email confirmation and recovery.

- `SignUpDraft`, `RecoveryDraft` and `NewPasswordDraft` check only the shape of the email and that the two password fields agree. The password rules are the server's: a weak password comes back as `AuthFailure.weakPassword`, with the server's `reasons`, and `userMessage` shows one line per reason (`WeakPasswordReason`; a code the app does not know is named as plain text).
- `AuthLinkHost.intent(of:)` reads an incoming `altune://auth/...` URL into a `LinkIntent`, and `LinkCompleter.complete` spends it. A credential is spent once: a second delivery shares the first one's outcome, and one that did not land can be opened again. An email link is refused while someone is signed in; a Google code may replace the session.
- `PkcePair` makes the verifier and its S256 challenge (the SHA-256 is the `Sha256Digest` port: the app hashes with `CryptoKitSha256`, and `AuthService` has an initializer without `digest` only where CryptoKit exists; Linux tests inject `HandWrittenSha256` from `AltuneAuthTesting`, and both run `Sha256DigestContract`). `VerifierStore` keeps the verifier between the request and the link; the default `MemoryVerifierStore` forgets it on relaunch, so the app passes a durable one: an email link can arrive hours later.
- `AuthFailure.userMessage(for:)` words a failure for the action. Nothing a link or the server says is shown: only its error code picks one of our words. The one exception is a weak password's reason codes: a code the app has no words for is shown as plain text inside our sentence.
- There is no client attempt lockout: the server answers 429.

Telemetry: `AccountFlows` (in `Shell/`) runs each account form for `AuthModel` and sends its planned events through `AccountTelemetry` with the generated builders (`signin_submitted` to `session_established`, `signup_submitted` to `signup_result` with the `mail_request_sent` to `mail_handoff_reported` pair, `recover_submitted` to `check_email_notice_shown`, `password_submitted` to `session_established` with `password_updated` to `others_revoke_finished`, `oauth_started` to `oauth_finished`, `auth_link_opened` to `link_outcome_shown`, `app_opened` to `session_resolved`, `signout_confirmed` to `signed_out_screen_shown` and `signout_finished`, and `failure_shown` for the sign-in, sign-up, recover and link areas). A journey that a tap began (`JourneyActionButton`) is handed in; a call with none begins its own. `AuthService` sends the session's own `refresh_started` to `refresh_done` and `refresh_failed` to `session_state`. `signout_finished` ends a sibling journey made with the same id (`AccountTelemetry.sibling`), because one journey ends once and two SLOs end on `signout_confirmed`. The cause a failure is reported with (`FailureCause`, in `Core/`) is read from what the client saw, and `reason_matches_cause` compares it with the words shown. `AccountEventRelay` holds events until the app's telemetry exists, since the telemetry needs the service as its token source. `Core/` never imports `AltuneTelemetry`; a failed send never reaches the caller.

A refresh that the server refuses for good (any status that is not 5xx, 408 or 429) ends the session. A refresh that fails for any other reason, including no network, keeps the session and tries again in 30 seconds. Expected outcomes are returned as `SessionRead` or thrown as `AuthFailure`; callers handle each case.

## Must not

- Import SwiftUI, Security or any UI or device framework: those live in the app target behind a port.
- Show a server message to the person: `AuthFailure.userMessage` words every failure.
- Read the clock or sleep other than through `WallClock`.
