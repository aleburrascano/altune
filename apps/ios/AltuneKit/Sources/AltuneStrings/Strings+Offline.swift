extension Strings {
    public enum Offline {}
}

extension Strings.Offline {
    public enum Alert {}
    public enum Glyph {}
    public enum Group {}
    public enum Menu {}
    public enum RemoveAll {}
    public enum Usage {}
}

extension Strings.Offline.Alert {
    public enum Dismiss {}
    public enum RemoveFailed {}
    public enum SaveFailed {}
    public enum StorageFull {}
}

extension Strings.Offline.Alert.Dismiss {
    public static let action = "OK"
}

extension Strings.Offline.Alert.RemoveFailed {
    public static func body(failed: Int, requested: Int) -> String {
        "\(failed) of \(requested) songs couldn't be removed from offline. Try again."
    }
    public static let title = "Some songs are still saved offline"
}

extension Strings.Offline.Alert.SaveFailed {
    public static func body(failed: Int, requested: Int) -> String {
        """
        \(failed) of \(requested) songs couldn't be saved offline. Retry them from each \
        song's menu.
        """
    }
    public static let title = "Some songs couldn't be saved offline"
}

extension Strings.Offline.Alert.StorageFull {
    public static let body = """
        Saving offline is paused because storage is full. Remove some songs from offline or free \
        up space, then try again.
        """
    public static let title = "Not enough storage"
}

extension Strings.Offline.Glyph {
    public enum Downloaded {}
    public enum Downloading {}
    public enum Failed {}
}

extension Strings.Offline.Glyph.Downloaded {
    public static let label = "Saved offline"
}

extension Strings.Offline.Glyph.Downloading {
    public static let label = "Saving offline"
}

extension Strings.Offline.Glyph.Failed {
    public static let label = "Couldn't save offline"
}

extension Strings.Offline.Group {
    public enum Nothing {}
    public enum RemoveAll {}
    public enum SaveAll {}
    public enum SaveRest {}
}

extension Strings.Offline.Group.Nothing {
    public static let empty = "Nothing to save offline yet"
}

extension Strings.Offline.Group.RemoveAll {
    public static let action = "Remove all from offline"
}

extension Strings.Offline.Group.SaveAll {
    public static func action(remaining: Int) -> String {
        "Save all offline (\(remaining))"
    }
}

extension Strings.Offline.Group.SaveRest {
    public static func action(remaining: Int) -> String {
        "Save rest offline (\(remaining))"
    }
}

extension Strings.Offline.Menu {
    public enum Cancel {}
    public enum Remove {}
    public enum Retry {}
    public enum Save {}
}

extension Strings.Offline.Menu.Cancel {
    public static let action = "Cancel saving offline"
}

extension Strings.Offline.Menu.Remove {
    public static let action = "Remove from offline"
}

extension Strings.Offline.Menu.Retry {
    public static let action = "Retry saving offline"
}

extension Strings.Offline.Menu.Save {
    public static let action = "Save offline"
}

extension Strings.Offline.RemoveAll {
    public enum Frees {}
    public enum Leftover {}
    public enum Partial {}
    public enum Songs {}
}

extension Strings.Offline.RemoveAll.Frees {
    public static func body(size: String) -> String {
        "Frees \(size) · songs stay in your library"
    }
}

extension Strings.Offline.RemoveAll.Leftover {
    public static func body(size: String) -> String {
        "Leftover offline files (\(size)) will be deleted from this device."
    }
}

extension Strings.Offline.RemoveAll.Partial {
    public static let failed = "Some songs couldn't be removed from offline — try again."
}

extension Strings.Offline.RemoveAll.Songs {
    public static func body(count: Int, size: String) -> String {
        count == 1
            ? """
            \(count) song (\(size)) will be deleted from this device. It stays in your library \
            and can be saved offline again.
            """
            : """
            \(count) songs (\(size)) will be deleted from this device. They stay in your library \
            and can be saved offline again.
            """
    }
}

extension Strings.Offline.Usage {
    public enum Leftover {}
    public enum None {}
}

extension Strings.Offline.Usage.Leftover {
    public static let title = "Leftover offline files"
}

extension Strings.Offline.Usage.None {
    public static let empty = "Nothing saved offline on this device"
}
