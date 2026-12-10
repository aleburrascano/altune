`AltuneAuth` owns who is signed in on this device, and how that session is stored, renewed and ended.

It ports the native (body) flow of `apps/expo/src/shared/auth`: password sign-in, one shared refresh, renewal 90 seconds before the access token expires, and a retry 30 seconds after a refresh the server could not answer.

- `Core/`: the rules and their types, as plain values and functions (`Session`, `AuthFailure`, `RenewalSchedule`, `SignInDraft`). It imports only `AltuneShared` and Foundation.
- `Ports/`: what the service needs from outside, named for the need: `SessionStore` (where the session is kept) and `AuthServer` (what the server answers). The Keychain adapter of `SessionStore` lives in the app target.
- `Shell/`: `AuthService` connects the core to the ports. It is the only owner of the session: the store holds it, the service decides when it is fresh, renewed or ended.
- `Adapters/`: the only part that knows the generated client (`AltuneAPI`). `OpenAPIAuthServer` turns responses and transport errors into `Session` or `AuthFailure`.

A refresh that the server refuses for good (any status that is not 5xx, 408 or 429) ends the session. A refresh that fails for any other reason, including no network, keeps the session and tries again in 30 seconds. Expected outcomes are returned as `SessionRead` or thrown as `AuthFailure`; callers handle each case.

## Must not

- Import SwiftUI, Security or any UI or device framework: those live in the app target behind a port.
- Show a server message to the person: `AuthFailure.userMessage` words every failure.
- Read the clock or sleep other than through `WallClock`.
