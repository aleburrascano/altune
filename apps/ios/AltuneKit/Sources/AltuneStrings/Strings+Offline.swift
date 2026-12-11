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
        "\(failed) of \(requested) downloads could not be removed. Try removing them again."
    }
    public static let title = "Some downloads remain"
}

extension Strings.Offline.Alert.SaveFailed {
    public static func body(failed: Int, requested: Int) -> String {
        "\(failed) of \(requested) downloads failed. Retry them from each song's menu."
    }
    public static let title = "Some downloads failed"
}

extension Strings.Offline.Alert.StorageFull {
    public static let body = """
        Downloads are paused because storage is full. Remove some downloads or free up space, \
        then try again.
        """
    public static let title = "Not enough storage"
}

extension Strings.Offline.Glyph {
    public enum Downloaded {}
    public enum Downloading {}
}

extension Strings.Offline.Glyph.Downloaded {
    public static let label = "Saved offline"
}

extension Strings.Offline.Glyph.Downloading {
    public static let label = "Downloading"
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
    public enum Save {}
}

extension Strings.Offline.Menu.Cancel {
    public static let action = "Cancel download"
}

extension Strings.Offline.Menu.Remove {
    public static let action = "Remove from offline"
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
        "Leftover download files (\(size)) will be deleted from this device."
    }
}

extension Strings.Offline.RemoveAll.Partial {
    public static let failed = "Some downloads couldn't be removed — try again."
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
    public static let title = "Leftover download files"
}

extension Strings.Offline.Usage.None {
    public static let empty = "No downloads on this device"
}
