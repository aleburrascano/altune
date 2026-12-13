extension Strings.Account.WeakPassword.Length {
    public static let body = "It is too short."
}

extension Strings.Account.WeakPassword.Unknown {
    public static func body(code: String) -> String {
        "It does not meet a requirement (code: \(code))."
    }
}
