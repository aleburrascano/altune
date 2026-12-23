import AltuneShared
import AltuneStrings

public enum SaveState: Equatable, Sendable {
    case add
    case saving
    case ready
    case failed
    case unknown

    package var text: String {
        switch self {
        case .add:
            return Strings.Search.Save.Add.action
        case .saving:
            return Strings.Search.Save.Saving.status
        case .ready:
            return Strings.Search.Save.Saved.status
        case .failed:
            return Strings.Search.Save.Retry.action
        case .unknown:
            return Strings.Library.Track.Ready.status
        }
    }

    func label(for title: String) -> String {
        switch self {
        case .add:
            return Strings.Search.Save.Add.label(title: title)
        case .saving:
            return Strings.Search.Save.Saving.label(title: title)
        case .ready, .unknown:
            return Strings.Search.Save.Saved.label(title: title)
        case .failed:
            return Strings.Search.Save.Retry.label(title: title)
        }
    }

    package var isActionable: Bool {
        switch self {
        case .add, .failed:
            return true
        case .saving, .ready, .unknown:
            return false
        }
    }

    package var explanation: String {
        switch self {
        case .add:
            return Strings.Search.Ownership.Add.status
        case .saving:
            return Strings.Search.Ownership.Saving.status
        case .ready, .unknown:
            return Strings.Search.Ownership.Ready.status
        case .failed:
            return Strings.Search.Ownership.Download.failed
        }
    }
}

extension Hit {
    package var saveState: SaveState {
        switch ownership?.status {
        case nil:
            return .add
        case .pending:
            return .saving
        case .ready:
            return .ready
        case .failed:
            return .failed
        case .unknown:
            return .unknown
        }
    }

    public var saveKey: SaveKey {
        SaveKey(identityKey?.value ?? favoriteKey?.value ?? "")
    }

    var isAcquiring: Bool {
        ownership?.status == .pending
    }

    package var playableTrack: PlayTrack? {
        guard let ownership, ownership.status == .ready else { return nil }
        return PlayTrack(
            trackID: ownership.trackID,
            title: title,
            artist: subtitle,
            artworkURL: imageURL,
            durationSeconds: durationSeconds,
            resultSignature: resultSignature
        )
    }

    package var canPlay: Bool {
        playableTrack != nil || (kind == .track && previewURL != nil)
    }

    public var libraryCountText: String? {
        guard kind.countsLibraryTracks, let owned = ownedCount, owned > 0 else { return nil }
        if let count = trackCount, count > 0 {
            return Strings.Search.Owned.Partial.body(owned: owned, total: count)
        }
        return Strings.Search.Owned.Count.body(count: owned)
    }
}

extension HitKind {
    fileprivate var countsLibraryTracks: Bool {
        switch self {
        case .album, .artist, .playlist, .other:
            return true
        case .track:
            return false
        }
    }
}

extension Sequence where Element == Hit {
    var anyAcquiring: Bool {
        contains { $0.isAcquiring }
    }

    var playableTracks: [PlayTrack] {
        compactMap(\.playableTrack)
    }
}

extension Hit {
    public var isRetry: Bool {
        saveState == .failed && ownership != nil
    }
}

extension Hit {
    package func saveFailure(_ failure: RequestFailure) -> String? {
        FailureMessage.text(
            failure,
            isRetry
                ? Strings.Search.Save.Retry.failed(reason:) : Strings.Search.Save.failed(reason:))
    }
}

package enum SaveGuard {
    package static func state(of hit: Hit, isSaving: Bool) -> SaveState {
        isSaving ? .saving : hit.saveState
    }

    package static func readFailureText(
        _ failure: RequestFailure?, isRowUnread: Bool, hasMessage: Bool
    ) -> String? {
        guard let failure, isRowUnread, !hasMessage else { return nil }
        return FailureMessage.text(failure, Strings.Search.Save.Refresh.failed(reason:))
    }

    package static func guardsAdded(_ added: Bool, showsList: Bool) -> Bool {
        added && showsList
    }

    package static func guarded(_ added: [Hit], showsList: Bool) -> [SaveKey] {
        guard guardsAdded(true, showsList: showsList) else { return [] }
        return added.map(\.saveKey)
    }

    package static func showsBusy(_ hit: Hit) -> Bool {
        !hit.isRetry
    }

    package static func isSaving(_ hit: Hit, isBusy: Bool, isUnread: Bool) -> Bool {
        isBusy || (isUnread && hit.saveState == .add)
    }

    package static func isSaving(_ hit: Hit, busy: Set<SaveKey>, unread: Set<SaveKey>) -> Bool {
        isSaving(hit, isBusy: busy.contains(hit.saveKey), isUnread: unread.contains(hit.saveKey))
    }

    package static func canSave(_ hit: Hit, isSaving: Bool) -> Bool {
        hit.saveState.isActionable && !isSaving
    }
}
