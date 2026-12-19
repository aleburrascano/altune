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

    package static func starts(isSaving: Bool, batch: [NewTrack]) -> Bool {
        !isSaving && !batch.isEmpty
    }

    package static func offered(_ tracks: [Hit], isSaving: (Hit) -> Bool) -> [Hit] {
        unsaved(tracks).filter { !isSaving($0) }
    }
}
