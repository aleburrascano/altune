extension Strings {
    public enum App {}
}

extension Strings.App {
    public enum LinkFailure {}
    public enum PasswordNotice {}
    public enum Restoring {}
}

extension Strings.App.LinkFailure {
    public enum Proceed {}
}

extension Strings.App.LinkFailure.Proceed {
    public static let action = "Continue"
}

extension Strings.App.PasswordNotice {
    public enum Dismiss {}
}

extension Strings.App.PasswordNotice.Dismiss {
    public static let action = "Dismiss"
}

extension Strings.App.Restoring {
    public static let status = "Restoring your session"
}
