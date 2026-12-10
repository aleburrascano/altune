public protocol AuthServer: Sendable {
    func signIn(email: String, password: String) async throws(AuthFailure) -> Session
    func refresh(refreshToken: String) async throws(AuthFailure) -> Session
    func signOut(accessToken: String) async throws(AuthFailure)
}
