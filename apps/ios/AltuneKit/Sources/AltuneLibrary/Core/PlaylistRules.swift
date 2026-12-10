public enum NameCheck: Equatable, Sendable {
    case valid(String)
    case problem(String)

    public var isValid: Bool {
        if case .valid = self { return true }
        return false
    }
}

/// A playlist just made, and what happened to the tracks that were to go in it. `outcome` is nil
/// when there were none to add, or when adding them failed (`addFailed`).
public struct CreatedPlaylist: Equatable, Sendable {
    public let playlist: Playlist
    public let outcome: AddOutcome?
    public let addFailed: Bool

    public init(playlist: Playlist, outcome: AddOutcome?, addFailed: Bool) {
        self.playlist = playlist
        self.outcome = outcome
        self.addFailed = addFailed
    }

    public var text: String {
        if addFailed {
            return
                "Created \(playlist.name), but the tracks could not be added. Add them from the playlist."
        }
        guard let outcome else { return "Created \(playlist.name)." }
        return
            "Created \(playlist.name). \(PlaylistRules.addedText(outcome, playlistName: playlist.name))"
    }
}

public enum PlaylistRules {
    /// The server counts the bytes of the UTF-8 name (`validatePlaylistName` in
    /// `apps/api/library/internal/domain/playlist.go`), not its characters.
    public static let maximumNameBytes = 100

    public static let tooLongMessage =
        "Use a shorter name, up to \(maximumNameBytes) bytes. "
        + "Plain letters count as 1; accented, non-Latin and emoji characters count as 2 to 4."

    public static func checkName(_ raw: String, current: String? = nil) -> NameCheck {
        let name = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        if name.isEmpty { return .problem("Give the playlist a name.") }
        if name.utf8.count > maximumNameBytes {
            return .problem(tooLongMessage)
        }
        if name == current { return .problem("That is already its name.") }
        return .valid(name)
    }

    public static func addedText(_ outcome: AddOutcome, playlistName: String) -> String {
        if outcome.added == 0 {
            return outcome.skipped == 1
                ? "Already in \(playlistName)."
                : "All \(outcome.skipped) tracks were already in \(playlistName)."
        }
        let added = outcome.added == 1 ? "Added to" : "Added \(outcome.added) tracks to"
        let skipped = outcome.skipped == 0 ? "" : " \(outcome.skipped) already there."
        return "\(added) \(playlistName).\(skipped)"
    }
}
