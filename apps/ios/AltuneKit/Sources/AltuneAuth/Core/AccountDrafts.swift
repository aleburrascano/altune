import AltuneStrings
import Foundation

public enum AccountFormText {
    public static let emailProblem = Strings.Account.EmailField.Invalid.failed
    public static let confirmProblem = Strings.Account.ConfirmPasswordField.Mismatch.failed
}

private func validEmail(_ raw: String) -> String? {
    let email = raw.trimmingCharacters(in: .whitespacesAndNewlines)
    return email.wholeMatch(of: #/[^\s@]+@[^\s@]+\.[^\s@]+/#) == nil ? nil : email
}

public struct SignUpRequest: Equatable, Sendable {
    public let email: String
    public let password: String

    fileprivate init(email: String, password: String) {
        self.email = email
        self.password = password
    }
}

public struct SignUpDraft: Equatable, Sendable {
    public var email: String
    public var password: String
    public var confirm: String

    public init(email: String = "", password: String = "", confirm: String = "") {
        self.email = email
        self.password = password
        self.confirm = confirm
    }

    public var emailProblem: String? {
        validEmail(email) == nil ? AccountFormText.emailProblem : nil
    }

    public var confirmProblem: String? {
        !confirm.isEmpty && confirm == password ? nil : AccountFormText.confirmProblem
    }

    public var canSubmit: Bool {
        request() != nil
    }

    public func request() -> SignUpRequest? {
        guard let email = validEmail(email), !password.isEmpty, confirmProblem == nil else {
            return nil
        }
        return SignUpRequest(email: email, password: password)
    }
}

public struct RecoveryRequest: Equatable, Sendable {
    public let email: String

    fileprivate init(email: String) {
        self.email = email
    }
}

public struct RecoveryDraft: Equatable, Sendable {
    public var email: String

    public init(email: String = "") {
        self.email = email
    }

    public var emailProblem: String? {
        validEmail(email) == nil ? AccountFormText.emailProblem : nil
    }

    public var canSubmit: Bool {
        request() != nil
    }

    public func request() -> RecoveryRequest? {
        validEmail(email).map(RecoveryRequest.init(email:))
    }
}

public struct NewPasswordRequest: Equatable, Sendable {
    public let password: String

    fileprivate init(password: String) {
        self.password = password
    }
}

public struct NewPasswordDraft: Equatable, Sendable {
    public var password: String
    public var confirm: String

    public init(password: String = "", confirm: String = "") {
        self.password = password
        self.confirm = confirm
    }

    public var confirmProblem: String? {
        !confirm.isEmpty && confirm == password ? nil : AccountFormText.confirmProblem
    }

    public var canSubmit: Bool {
        request() != nil
    }

    public func request() -> NewPasswordRequest? {
        guard !password.isEmpty, confirmProblem == nil else { return nil }
        return NewPasswordRequest(password: password)
    }
}
