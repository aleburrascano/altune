import Foundation

public protocol AuthServer: Sendable {
    func signIn(email: String, password: String) async throws(AuthFailure) -> Session
    func refresh(refreshToken: String) async throws(AuthFailure) -> Session
    func signOut(accessToken: String) async throws(AuthFailure)

    /// Ends every session of the account except the one `accessToken` belongs to.
    func signOutOthers(accessToken: String) async throws(AuthFailure)
    func signUp(
        email: String, password: String, challenge: String, redirectTo: String
    ) async throws(AuthFailure) -> SignUpOutcome
    func requestPasswordReset(
        email: String, challenge: String, redirectTo: String
    ) async throws(AuthFailure)
    func updatePassword(_ password: String, accessToken: String) async throws(AuthFailure)
    /// Spends the code of a PKCE round trip: Google sign-in, or an email link that carries one.
    func exchangeCode(_ code: String, verifier: String) async throws(AuthFailure) -> Session
    /// Spends the token hash of an email link.
    func verify(type: LinkType, tokenHash: String) async throws(AuthFailure) -> Session
    /// Where the browser goes to sign in with Google. Nothing is sent from here.
    func googleAuthorizeURL(challenge: String, redirectTo: String) -> URL
}
