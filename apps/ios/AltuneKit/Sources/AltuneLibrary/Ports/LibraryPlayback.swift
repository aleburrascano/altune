/// What the library screens ask of the player. Every method gets only tracks that are ready to
/// play, and returns a notice to show (or nil). The player fills this in; until then
/// `NoLibraryPlayback` answers.
public protocol LibraryPlayback: Sendable {
    func play(_ track: LibraryEntry, in tracks: [LibraryEntry]) -> String?
    func play(all tracks: [LibraryEntry]) -> String?
    func shuffle(_ tracks: [LibraryEntry]) -> String?
    func addToQueue(_ tracks: [LibraryEntry]) -> String?
}

/// Starts nothing and says so.
public struct NoLibraryPlayback: LibraryPlayback {
    public static let notice = "The player is coming soon."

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
