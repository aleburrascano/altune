import AltuneAuth

public struct SignUpCall: Equatable, Sendable {
    public let email: String
    public let password: String
    public let challenge: String
    public let redirectTo: String

    public init(email: String, password: String, challenge: String, redirectTo: String) {
        self.email = email
        self.password = password
        self.challenge = challenge
        self.redirectTo = redirectTo
    }
}

public struct RecoveryCall: Equatable, Sendable {
    public let email: String
    public let challenge: String
    public let redirectTo: String

    public init(email: String, challenge: String, redirectTo: String) {
        self.email = email
        self.challenge = challenge
        self.redirectTo = redirectTo
    }
}

public struct PasswordUpdateCall: Equatable, Sendable {
    public let password: String
    public let accessToken: String

    public init(password: String, accessToken: String) {
        self.password = password
        self.accessToken = accessToken
    }
}

public struct ExchangeCall: Equatable, Sendable {
    public let code: String
    public let verifier: String

    public init(code: String, verifier: String) {
        self.code = code
        self.verifier = verifier
    }
}

public struct VerifyCall: Equatable, Sendable {
    public let type: LinkType
    public let tokenHash: String

    public init(type: LinkType, tokenHash: String) {
        self.type = type
        self.tokenHash = tokenHash
    }
}
