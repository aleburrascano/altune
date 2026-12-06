import Foundation

public struct SignInRequest: Equatable, Sendable {
    public let email: String
    public let password: String

    fileprivate init(email: String, password: String) {
        self.email = email
        self.password = password
    }
}

public struct SignInDraft: Equatable, Sendable {
    public var email: String
    public var password: String

    public init(email: String = "", password: String = "") {
        self.email = email
        self.password = password
    }

    public var canSubmit: Bool {
        request() != nil
    }

    public func request() -> SignInRequest? {
        let trimmedEmail = email.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmedEmail.isEmpty, !password.isEmpty else { return nil }
        return SignInRequest(email: trimmedEmail, password: password)
    }
}
