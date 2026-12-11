import AltuneStrings

public enum NameCheck: Equatable, Sendable {
    case valid(String)
    case problem(String)

    public var isValid: Bool {
        if case .valid = self { return true }
        return false
    }
}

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
        let created = Strings.Library.AddToPlaylist.Created.status(name: playlist.name)
        guard let outcome else { return created }
        return "\(created) \(PlaylistRules.addedText(outcome, playlistName: playlist.name))"
    }
}

public enum PlaylistRules {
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
            return Strings.Library.AddToPlaylist.AlreadyThere.status(
                count: outcome.skipped, name: playlistName)
        }
        let added = Strings.Library.AddToPlaylist.Added.status(
            count: outcome.added, name: playlistName)
        guard outcome.skipped > 0 else { return added }
        return "\(added) \(Strings.Library.AddToPlaylist.Skipped.status(count: outcome.skipped))"
    }
}
