import AltuneShared
import AltuneStrings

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

extension Load where Value == HitList {
    package var listView: ListView {
        switch self {
        case .loading:
            return .loading
        case .failed(let failure):
            return .error(Strings.Search.Load.failed(reason: failure.reason))
        case .loaded(let list):
            guard list.items.isEmpty else { return .items(list.items) }
            switch list.outcome {
            case .pending:
                return .pending
            case .failed:
                return .failed
            case .answered:
                return .empty
            }
        }
    }
}
