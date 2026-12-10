public protocol AccessTokenSource: Sendable {
    func accessToken() async -> String?
}
