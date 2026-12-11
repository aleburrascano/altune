`AltuneAuth` owns who is signed in on this device, and how that session is stored, renewed and ended.

It ports the native (body) flow of `apps/expo/src/shared/auth`: password sign-in, one shared refresh, renewal 90 seconds before the access token expires, and a retry 30 seconds after a refresh the server could not answer.

- `Core/`: the rules and their types, as plain values and functions (`Session`, `AuthFailure`, `RenewalSchedule`, `SignInDraft`). It imports only `AltuneShared`, `AltuneStrings` and Foundation.
- `Ports/`: what the service needs from outside, named for the need: `SessionStore` (where the session is kept) and `AuthServer` (what the server answers). The Keychain adapter of `SessionStore` lives in the app target.
- `Shell/`: `AuthService` connects the core to the ports. It is the only owner of the session: the store holds it, the service decides when it is fresh, renewed or ended.
- `Adapters/`: the only part that knows the generated client (`AltuneAPI`). `OpenAPIAuthServer` turns responses and transport errors into `Session` or `AuthFailure`.

It also ports the account flows of `apps/expo/src/features/account` and `apps/web/src/features/account`: sign-up, password reset (`requestPasswordReset`), choosing a new password (`updatePassword`, then the other sessions end), Google sign-in with PKCE (`googleSignInURL`, then the link that comes back), and the `verify` links of email confirmation and recovery.

- `SignUpDraft`, `RecoveryDraft` and `NewPasswordDraft` check only the shape of the email and that the two password fields agree. The password rules are the server's: a weak password comes back as `AuthFailure.weakPassword`.
- `AuthLinkHost.intent(of:)` reads an incoming `altune://auth/...` URL into a `LinkIntent`, and `LinkCompleter.complete` spends it. A credential is spent once: a second delivery shares the first one's outcome, and one that did not land can be opened again. An email link is refused while someone is signed in; a Google code may replace the session.
- `PkcePair` makes the verifier and its S256 challenge (the SHA-256 is the `Sha256Digest` port: the app hashes with `CryptoKitSha256`, and `AuthService` has an initializer without `digest` only where CryptoKit exists; Linux tests inject `HandWrittenSha256` from `AltuneAuthTesting`, and both run `Sha256DigestContract`). `VerifierStore` keeps the verifier between the request and the link; the default `MemoryVerifierStore` forgets it on relaunch, so the app passes a durable one: an email link can arrive hours later.
- `AuthFailure.userMessage(for:)` words a failure for the action. Nothing a link or the server says is shown: only its error code picks one of our words.
- There is no client attempt lockout: the server answers 429.

A refresh that the server refuses for good (any status that is not 5xx, 408 or 429) ends the session. A refresh that fails for any other reason, including no network, keeps the session and tries again in 30 seconds. Expected outcomes are returned as `SessionRead` or thrown as `AuthFailure`; callers handle each case.

## Must not

- Import SwiftUI, Security or any UI or device framework: those live in the app target behind a port.
- Show a server message to the person: `AuthFailure.userMessage` words every failure.
- Read the clock or sleep other than through `WallClock`.
