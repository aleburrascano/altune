import AltuneStrings

public protocol LibraryPlayback: Sendable {
    func play(_ track: LibraryEntry, in tracks: [LibraryEntry]) -> String?
    func play(all tracks: [LibraryEntry]) -> String?
    func shuffle(_ tracks: [LibraryEntry]) -> String?
    func addToQueue(_ tracks: [LibraryEntry]) -> String?
}

public struct NoLibraryPlayback: LibraryPlayback {
    public static let notice = Strings.Playback.Player.ComingSoon.status

    public init() {}

    public func play(_ track: LibraryEntry, in tracks: [LibraryEntry]) -> String? {
        Self.notice
    }

    public func play(all tracks: [LibraryEntry]) -> String? {
        Self.notice
    }

    public func shuffle(_ tracks: [LibraryEntry]) -> String? {
        Self.notice
    }

    public func addToQueue(_ tracks: [LibraryEntry]) -> String? {
        Self.notice
    }
}
