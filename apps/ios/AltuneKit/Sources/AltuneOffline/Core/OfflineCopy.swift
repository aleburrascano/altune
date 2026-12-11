import AltuneStrings
import Foundation

public enum SavedGlyph: Equatable, Sendable {
    case downloaded
    case downloading
    case failed

    public var label: String {
        switch self {
        case .downloaded: Strings.Offline.Glyph.Downloaded.label
        case .downloading: Strings.Offline.Glyph.Downloading.label
        case .failed: Strings.Library.Track.Failed.status
        }
    }
}

public enum SaveAction: Equatable, Sendable {
    case save
    case remove
}

public struct SavedStatusDisplay: Equatable, Sendable {
    public let glyph: SavedGlyph?
    public let menuLabel: String
    public let menuAction: SaveAction

    public static func of(_ status: PinStatus?) -> SavedStatusDisplay {
        switch status {
        case nil:
            SavedStatusDisplay(
                glyph: nil, menuLabel: Strings.Offline.Menu.Save.action, menuAction: .save)
        case .ready:
            SavedStatusDisplay(
                glyph: .downloaded, menuLabel: Strings.Offline.Menu.Remove.action,
                menuAction: .remove)
        case .queued, .downloading:
            SavedStatusDisplay(
                glyph: .downloading, menuLabel: Strings.Offline.Menu.Cancel.action,
                menuAction: .remove)
        case .failed:
            SavedStatusDisplay(
                glyph: .failed, menuLabel: Strings.Library.Track.Retry.action, menuAction: .save)
        }
    }
}

public struct OfflineEligibility: Equatable, Sendable {
    public let downloadableIDs: [String]
    public let savedCount: Int

    public init(readyIDs: [String], status: (String) -> PinStatus?) {
        downloadableIDs = readyIDs
        savedCount = readyIDs.filter { status($0) == .ready }.count
    }

    public var allSaved: Bool {
        !downloadableIDs.isEmpty && savedCount == downloadableIDs.count
    }

    public var remaining: Int {
        downloadableIDs.count - savedCount
    }

    public var selectionLabel: String {
        allSaved ? Strings.Offline.Menu.Remove.action : Strings.Offline.Menu.Save.action
    }

    public var groupAction: GroupAction {
        if downloadableIDs.isEmpty { return .nothing }
        if allSaved { return .removeAll }
        let label =
            savedCount > 0
            ? Strings.Offline.Group.SaveRest.action(remaining: remaining)
            : Strings.Offline.Group.SaveAll.action(remaining: remaining)
        return .saveRemaining(label: label)
    }

    public enum GroupAction: Equatable, Sendable {
        case nothing
        case removeAll
        case saveRemaining(label: String)

        public var label: String {
            switch self {
            case .nothing: Strings.Offline.Group.Nothing.empty
            case .removeAll: Strings.Offline.Group.RemoveAll.action
            case .saveRemaining(let label): label
            }
        }
    }
}

public struct OfflineAlert: Equatable, Sendable {
    public let title: String
    public let message: String

    public static let storageFull = OfflineAlert(
        title: "Not enough storage",
        message:
            "Downloads are paused because storage is full. Remove some downloads or free up space, then try again."
    )

    public static func saveFailed(requested: Int, failed: Int) -> OfflineAlert {
        OfflineAlert(
            title: "Some downloads failed",
            message:
                "\(failed) of \(requested) downloads failed. Retry them from each song's menu.")
    }

    public static func removeFailed(requested: Int, failed: Int) -> OfflineAlert? {
        guard failed > 0 else { return nil }
        return OfflineAlert(
            title: "Some downloads remain",
            message:
                "\(failed) of \(requested) downloads could not be removed. Try removing them again."
        )
    }

    public static func refusal(_ refused: PinAdmission?, requested: Int) -> OfflineAlert? {
        switch refused {
        case nil, .accepted?: nil
        case .storageFull?: storageFull
        case .notSignedIn?, .invalidTrack?: saveFailed(requested: requested, failed: requested)
        }
    }
}

public struct DownloadStats: Equatable, Sendable {
    public enum Usage: Equatable, Sendable {
        case none
        case leftover
        case tracks
    }

    public static let partialRemovalMessage =
        "Some downloads couldn't be removed \u{2014} try again."

    public let trackCount: Int
    public let bytes: Int64

    public init(readyCount: Int, bytes: Int64) {
        trackCount = readyCount
        self.bytes = bytes
    }

    public var usage: Usage {
        if trackCount > 0 { return .tracks }
        return bytes > 0 ? .leftover : .none
    }

    public var sizeLabel: String {
        ByteSize.label(bytes)
    }

    public var tracksLabel: String {
        Strings.Library.Tracks.count(count: trackCount)
    }

    public var usageLabel: String {
        switch usage {
        case .tracks: tracksLabel
        case .leftover: Strings.Offline.Usage.Leftover.title
        case .none: Strings.Offline.Usage.None.empty
        }
    }

    public var usageDetail: String? {
        usage == .none ? nil : sizeLabel
    }

    public var removeDetail: String {
        Strings.Offline.RemoveAll.Frees.body(size: sizeLabel)
    }

    public var removeConfirmBody: String {
        if trackCount == 0 {
            return Strings.Offline.RemoveAll.Leftover.body(size: sizeLabel)
        }
        return Strings.Offline.RemoveAll.Songs.body(count: trackCount, size: sizeLabel)
    }
}

public enum ByteSize {
    private static let unit = 1024.0
    private static let oneDecimalBelow = 10.0
    private static let units = ["KB", "MB", "GB"]

    public static func label(_ bytes: Int64) -> String {
        guard Double(bytes) >= unit else { return "\(bytes) B" }
        var value = Double(bytes) / unit
        var index = 0
        while value >= unit && index < units.count - 1 {
            value /= unit
            index += 1
        }
        let text =
            value < oneDecimalBelow
            ? String(format: "%.1f", value) : String(Int(value.rounded()))
        return "\(text) \(units[index])"
    }
}
