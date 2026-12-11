extension Strings {
    public enum Common {}
}

extension Strings.Common {
    public enum Cancel {}
    public enum Retry {}
}

extension Strings.Common.Cancel {
    public static let action = "Cancel"
}

extension Strings.Common.Retry {
    public static let action = "Try again"
}
