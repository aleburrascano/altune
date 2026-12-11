import AltuneStrings

public enum RequestFailure: Error, Equatable, Sendable {
    case offline
    case timedOut
    case refused(FailureKind)
    case unreadableReply
    case cancelled
}

extension RequestFailure {
    public var isGone: Bool {
        self == .refused(.notFound)
    }

    public var reason: String {
        switch self {
        case .offline:
            return Strings.Error.Kind.Offline.body
        case .timedOut, .refused(.timeout):
            return Strings.Error.Kind.Timeout.body
        case .unreadableReply:
            return Strings.Error.Kind.Unreadable.body
        case .cancelled:
            return Strings.Error.Kind.Cancelled.body
        case .refused(.unauthorized):
            return Strings.Error.Kind.Unauthorized.body
        case .refused(.rateLimited):
            return Strings.Error.Kind.RateLimited.body
        case .refused(.conflict):
            return Strings.Error.Kind.NotAllowed.body
        case .refused(.server):
            return Strings.Error.Kind.Server.body
        case .refused(.notFound):
            return Strings.Error.Kind.NotFound.body
        case .refused(.rejected), .refused(.unknown):
            return Strings.Error.Kind.Unknown.body
        }
    }
}

public enum Load<Value: Sendable>: Sendable {
    case loading
    case loaded(Value)
    case failed(RequestFailure)
}

extension Load: Equatable where Value: Equatable {}

extension Load {
    public var value: Value? {
        guard case .loaded(let value) = self else { return nil }
        return value
    }

    public func map<Mapped: Sendable>(_ transform: (Value) -> Mapped) -> Load<Mapped> {
        switch self {
        case .loading:
            return .loading
        case .failed(let failure):
            return .failed(failure)
        case .loaded(let value):
            return .loaded(transform(value))
        }
    }
}
