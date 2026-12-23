import AltuneShared
import AltuneStrings

public enum ResolutionPhase: Equatable, Sendable {
    case loading
    case failed(String)
    case missing
    case ready(Hit)

    var hit: Hit? {
        guard case .ready(let hit) = self else { return nil }
        return hit
    }

    package func after(_ found: Hit?) -> ResolutionPhase {
        if let found { return .ready(found) }
        return hit == nil ? .missing : self
    }

    package func reports(_ failure: RequestFailure) -> Bool {
        ReadFailure(failure, isShowingValue: hit != nil) == .reported
    }

    package func after(_ failure: RequestFailure) -> ResolutionPhase {
        guard hit == nil, failure != .cancelled else { return self }
        return .failed(Strings.Search.Load.failed(reason: failure.reason))
    }
}

extension DetailTarget {
    static let lookupLimit = 20

    package func found(in page: SearchPage) -> Hit? {
        page.results.first(where: matches)
    }

    package var lookupRequest: SearchRequest? {
        query.map {
            SearchRequest(query: $0, limit: Self.lookupLimit) { $0.kinds = [kind.hitKind] }
        }
    }
}

extension ResolutionPhase: ShowsLoading {
    package var showsLoading: Bool {
        self == .loading
    }
}
