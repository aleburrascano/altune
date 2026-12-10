public enum SaveState: Equatable, Sendable {
    case add
    case saving
    case ready
    case failed
    case unknown

    public var text: String {
        switch self {
        case .add:
            return "Save"
        case .saving:
            return "Saving…"
        case .ready:
            return "Saved"
        case .failed:
            return "Retry"
        case .unknown:
            return "In library"
        }
    }

    public func label(for title: String) -> String {
        switch self {
        case .add:
            return "Save \(title) to your library"
        case .saving:
            return "\(title) is downloading"
        case .ready, .unknown:
            return "\(title) is in your library"
        case .failed:
            return "Retry saving \(title)"
        }
    }

    public var isActionable: Bool {
        self == .add || self == .failed
    }

    public var explanation: String {
        switch self {
        case .add:
            return "Not in your library yet. Save it to download it."
        case .saving:
            return "Downloading to your library…"
        case .ready, .unknown:
            return "In your library."
        case .failed:
            return "The download failed. Press Retry to try again."
        }
    }
}

extension Hit {
    public var saveState: SaveState {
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

    public var isAcquiring: Bool {
        ownership?.status == .pending
    }

    public var playableTrack: PlayTrack? {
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

    public var canPlay: Bool {
        playableTrack != nil || (kind == .track && previewURL != nil)
    }

    public var libraryCountText: String? {
        guard kind != .track, let owned = ownedCount, owned > 0 else { return nil }
        if let count = trackCount, count > 0 {
            return "\(owned) of \(count) in your library"
        }
        return "\(owned) in your library"
    }
}

extension Sequence where Element == Hit {
    public var anyAcquiring: Bool {
        contains { $0.isAcquiring }
    }

    public var playableTracks: [PlayTrack] {
        compactMap(\.playableTrack)
    }
}
