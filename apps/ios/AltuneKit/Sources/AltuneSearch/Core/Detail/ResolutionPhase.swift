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

extension ResolutionPhase: ShowsLoading {
    package var showsLoading: Bool {
        self == .loading
    }
}
