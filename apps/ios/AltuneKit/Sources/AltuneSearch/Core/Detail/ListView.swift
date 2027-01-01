public enum ListView: Equatable, Sendable {
    case loading
    case error(String)
    case pending
    case failed
    case empty
    case items([Hit])
}

extension ListView {
    static func album(_ phase: ResolutionPhase, tracks: [Hit]) -> ListView {
        guard phase.hit != nil else { return .loading }
        return tracks.isEmpty ? .empty : .items(tracks)
    }
}
