import AltuneStrings

public enum WeakPasswordReason {
    public static func line(for code: String) -> String {
        switch code {
        case "length":
            return Strings.Account.WeakPassword.Length.body
        case "characters":
            return Strings.Account.WeakPassword.Characters.body
        default:
            return Strings.Account.WeakPassword.Unknown.body(code: code)
        }
    }

    public static func lines(for codes: [String]) -> [String] {
        codes.map(line(for:))
    }
}
