public struct SyncedLine: Equatable, Sendable {
    public let line: String
    public let milliseconds: Int

    public init(line: String, milliseconds: Int) {
        self.line = line
        self.milliseconds = milliseconds
    }

    private static let instrumentalMark = "♪"
    private static let instrumentalLabel = "Instrumental"

    /// What a screen draws; an empty line is an instrumental break.
    public var text: String {
        line.isEmpty ? Self.instrumentalMark : line
    }

    /// What VoiceOver reads.
    public var accessibilityLabel: String {
        line.isEmpty ? Self.instrumentalLabel : line
    }
}

public struct Lyrics: Equatable, Sendable {
    public let plain: String
    public let syncedLines: [SyncedLine]
    public let writers: [String]
    public let copyright: String

    public init(plain: String, syncedLines: [SyncedLine], writers: [String], copyright: String) {
        self.plain = plain
        self.syncedLines = syncedLines
        self.writers = writers
        self.copyright = copyright
    }
}

/// What the lyrics are asked for: the track's title and artist. The server matches them.
public struct LyricsRequest: Equatable, Hashable, Sendable {
    public let title: String
    public let artist: String

    public init(title: String, artist: String) {
        self.title = title
        self.artist = artist
    }
}

public enum LyricsView: Equatable, Sendable {
    case loading
    case error
    case unavailable
    case synced
    case plain
}

/// Which lyrics view shows, and which line is being sung (`extras/lyrics.json`).
public enum LyricsRules {
    /// The index of the last line at or before the position; `-1` before the first line, with
    /// no lines, or with no position.
    public static func activeLine(in lines: [SyncedLine], positionMs: Int?) -> Int {
        guard let positionMs else { return -1 }
        var active = -1
        for (index, line) in lines.enumerated() {
            if line.milliseconds > positionMs { break }
            active = index
        }
        return active
    }

    public static func view(loading: Bool, failed: Bool, lyrics: Lyrics?) -> LyricsView {
        if loading { return .loading }
        if failed { return .error }
        if let lyrics, !lyrics.syncedLines.isEmpty { return .synced }
        if let lyrics, !lyrics.plain.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
            return .plain
        }
        return .unavailable
    }
}
