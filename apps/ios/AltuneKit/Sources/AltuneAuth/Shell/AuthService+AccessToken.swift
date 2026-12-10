import AltuneShared

extension AuthService: AccessTokenSource {
    public func accessToken() async -> String? {
        guard case .signedIn(let session) = await currentSession() else { return nil }
        return session.accessToken
    }
}
