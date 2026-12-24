import AltuneStrings

package struct SaveAllOutcome: Equatable, Sendable {
    let saved: Int
    let failed: Int

    package init(saved: Int, failed: Int) {
        self.saved = saved
        self.failed = failed
    }

    package init(asked: Int, added: Int) {
        self.init(saved: added, failed: asked - added)
    }

    package var text: String {
        guard failed > 0 else { return Strings.Search.Album.Saved.status(count: saved) }
        return Strings.Search.Album.SaveAll.failed(saved: saved, failed: failed)
    }
}

enum SaveAllState: Equatable, Sendable {
    case idle
    case saving
    case finishing(SaveAllOutcome)
    case ended(SaveAllOutcome)

    var isSaving: Bool {
        switch self {
        case .saving, .finishing:
            return true
        case .idle, .ended:
            return false
        }
    }

    var outcome: SaveAllOutcome? {
        switch self {
        case .idle, .saving:
            return nil
        case .finishing(let outcome), .ended(let outcome):
            return outcome
        }
    }
}

package enum SaveAll {
    static let maximumInFlight = 4

    package static func unsaved(_ tracks: [Hit]) -> [Hit] {
        tracks.filter { $0.kind == .track && $0.ownership == nil }
    }

    package static func batch(_ unsaved: [Hit], from album: Hit) -> [NewTrack] {
        unsaved.map { NewTrack(hit: $0, from: album) }
    }

    package static func added(_ indices: [Int], of unsaved: [Hit]) -> [Hit] {
        indices.sorted().map { unsaved[$0] }
    }

    package static func starts(isSaving: Bool, batch: [NewTrack]) -> Bool {
        !isSaving && !batch.isEmpty
    }

    package static func offered(_ tracks: [Hit], isSaving: (Hit) -> Bool) -> [Hit] {
        unsaved(tracks).filter { !isSaving($0) }
    }
}
