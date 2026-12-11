extension Strings {
    public enum Settings {}
}

extension Strings.Settings {
    public enum Account {}
    public enum Appearance {}
    public enum ClearHistory {}
    public enum Danger {}
    public enum Featured {}
    public enum Library {}
    public enum Offline {}
    public enum Screen {}
    public enum Theme {}
    public enum Version {}
}

extension Strings.Settings.Account {
    public enum SignedIn {}
    public enum SignedOut {}
    public static let title = "Account"
}

extension Strings.Settings.Account.SignedIn {
    public static let body = "Signed in"
}

extension Strings.Settings.Account.SignedOut {
    public static let body = "Not signed in"
}

extension Strings.Settings.Appearance {
    public static let title = "Appearance"
}

extension Strings.Settings.ClearHistory {
    public enum Idle {}
    public enum Sheet {}
    public static let action = "Clear search history"
    public static func failed(reason: String) -> String {
        "Couldn't clear your search history. \(reason) Try again."
    }
}

extension Strings.Settings.ClearHistory.Idle {
    public static let body = "Deletes your recent searches."
}

extension Strings.Settings.ClearHistory.Sheet {
    public static let action = "Clear history"
    public static let body = "Your recent searches are deleted. This cannot be undone."
    public static let title = "Clear your search history?"
}

extension Strings.Settings.Danger {
    public static let title = "Danger zone"
}

extension Strings.Settings.Featured {
    public enum Idle {}
    public enum Incomplete {}
    public enum Retry {}
    public enum Run {}
    public static let action = "Resolve featured artists"
    public static func failed(reason: String) -> String {
        "Couldn't resolve featured artists. \(reason) Try again."
    }
}

extension Strings.Settings.Featured.Idle {
    public static let body = "Finds the guest artists on songs you saved earlier."
}

extension Strings.Settings.Featured.Incomplete {
    public static func failed(summary: String) -> String {
        "Couldn't finish resolving featured artists. \(summary) Try again."
    }
}

extension Strings.Settings.Featured.Retry {
    public static let status = "Retry"
}

extension Strings.Settings.Featured.Run {
    public static let status = "Run"
}

extension Strings.Settings.Library {
    public static let title = "Library"
}

extension Strings.Settings.Offline {
    public enum RemoveAll {}
    public static let title = "Saved offline"
}

extension Strings.Settings.Offline.RemoveAll {
    public enum Confirm {}
    public static let action = "Remove all from offline"
    public static let failed = "Failed"
}

extension Strings.Settings.Offline.RemoveAll.Confirm {
    public static let action = "Remove"
    public static let title = "Remove all from offline?"
}

extension Strings.Settings.Screen {
    public static let title = "Settings"
}

extension Strings.Settings.Theme {
    public enum Dark {}
    public enum Light {}
    public enum System {}
    public static let title = "Theme"
}

extension Strings.Settings.Theme.Dark {
    public static let title = "Dark"
}

extension Strings.Settings.Theme.Light {
    public static let title = "Light"
}

extension Strings.Settings.Theme.System {
    public static let title = "System"
}

extension Strings.Settings.Version {
    public static func title(version: String) -> String {
        "Altune \(version)"
    }
}
