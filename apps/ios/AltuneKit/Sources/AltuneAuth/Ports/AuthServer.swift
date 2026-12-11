import Foundation

public protocol AuthServer: Sendable {
    func signIn(email: String, password: String) async throws(AuthFailure) -> Session
    func refresh(refreshToken: String) async throws(AuthFailure) -> Session
    func signOut(accessToken: String) async throws(AuthFailure)

    func signOutOthers(accessToken: String) async throws(AuthFailure)
    func signUp(
        email: String, password: String, challenge: String, redirectTo: String
    ) async throws(AuthFailure) -> SignUpOutcome
    func requestPasswordReset(
        email: String, challenge: String, redirectTo: String
    ) async throws(AuthFailure)
    func updatePassword(_ password: String, accessToken: String) async throws(AuthFailure)
    func exchangeCode(_ code: String, verifier: String) async throws(AuthFailure) -> Session
    func verify(type: LinkType, tokenHash: String) async throws(AuthFailure) -> Session
    func googleAuthorizeURL(challenge: String, redirectTo: String) -> URL
}
