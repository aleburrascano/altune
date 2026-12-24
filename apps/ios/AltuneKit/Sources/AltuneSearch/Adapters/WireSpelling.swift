import AltuneAPI

extension WireMapping {
    static func kind(_ wire: Wire.ResultKindName) -> HitKind {
        switch wire {
        case .track:
            return .track
        case .album:
            return .album
        case .artist:
            return .artist
        case .playlist:
            return .playlist
        case .unknown:
            return .other
        }
    }

    static func section(_ wire: Wire.ResultKindName) -> FavoriteSection? {
        switch wire {
        case .artist:
            return .artist
        case .album:
            return .album
        case .track:
            return .track
        case .playlist:
            return .playlist
        case .unknown:
            return nil
        }
    }

    static func confidence(_ wire: Wire.ConfidenceName) -> Confidence {
        switch wire {
        case .low:
            return .low
        case .medium:
            return .medium
        case .high:
            return .high
        }
    }

    static func name(_ kind: HitKind) -> Wire.ResultKindName {
        switch kind {
        case .track:
            return .track
        case .album:
            return .album
        case .artist:
            return .artist
        case .playlist:
            return .playlist
        case .other:
            return .unknown
        }
    }

    static func name(_ section: FavoriteSection) -> Wire.ResultKindName {
        switch section {
        case .artist:
            return .artist
        case .album:
            return .album
        case .track:
            return .track
        case .playlist:
            return .playlist
        }
    }
}
