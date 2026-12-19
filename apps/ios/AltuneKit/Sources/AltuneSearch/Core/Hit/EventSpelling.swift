package enum EventSpelling {
    package static func kind(_ kind: HitKind) -> String {
        switch kind {
        case .track:
            return "track"
        case .album:
            return "album"
        case .artist:
            return "artist"
        case .playlist:
            return "playlist"
        case .other:
            return "other"
        }
    }

    package static func confidence(_ confidence: Confidence) -> String {
        switch confidence {
        case .low:
            return "low"
        case .medium:
            return "medium"
        case .high:
            return "high"
        }
    }
}
