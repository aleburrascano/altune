extension Strings {
    public enum Error {}
}

extension Strings.Error {
    public enum Kind {}
}

extension Strings.Error.Kind {
    public enum Cancelled {}
    public enum NotAllowed {}
    public enum NotFound {}
    public enum Offline {}
    public enum RateLimited {}
    public enum Server {}
    public enum Timeout {}
    public enum Unauthorized {}
    public enum Unknown {}
    public enum Unreadable {}
}

extension Strings.Error.Kind.Cancelled {
    public static let body = "The request was cancelled."
}

extension Strings.Error.Kind.NotAllowed {
    public static let body = "That is not allowed right now."
}

extension Strings.Error.Kind.NotFound {
    public static let body = "It could not be found."
}

extension Strings.Error.Kind.Offline {
    public static let body = "You seem to be offline."
}

extension Strings.Error.Kind.RateLimited {
    public static let body = "Too many requests. Wait a moment."
}

extension Strings.Error.Kind.Server {
    public static let body = "The server had a problem."
}

extension Strings.Error.Kind.Timeout {
    public static let body = "The server took too long to answer."
}

extension Strings.Error.Kind.Unauthorized {
    public static let body = "Your session has ended. Sign in again."
}

extension Strings.Error.Kind.Unknown {
    public static let body = "Something went wrong."
}

extension Strings.Error.Kind.Unreadable {
    public static let body = "Altune sent a reply this app can't read."
}
