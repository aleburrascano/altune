import AltuneStrings

package struct SaveAllOutcome: Equatable, Sendable {
    public let saved: Int
    public let failed: Int

    package init(saved: Int, failed: Int) {
        self.saved = saved
        self.failed = failed
    }

    public var text: String {
        guard failed > 0 else { return Strings.Search.Album.Saved.status(count: saved) }
        return Strings.Search.Album.SaveAll.failed(saved: saved, failed: failed)
    }
}

public enum SaveAll {
    package static let maximumInFlight = 4

    package static func unsaved(_ tracks: [Hit]) -> [Hit] {
        tracks.filter { $0.kind == .track && $0.ownership == nil }
    }

    package static func playTitle(playable: Int) -> String {
        playable == 0
            ? Strings.Library.Track.Play.action
            : Strings.Search.Album.PlayAll.action(count: playable)
    }

    package static func saveAllTitle(isSaving: Bool, unsaved: Int) -> String {
        isSaving
            ? Strings.Search.Save.Saving.status
            : Strings.Search.Album.SaveAll.action(count: unsaved)
    }
}
