public enum RequestFailure: Error, Equatable, Sendable {
    case offline
    case timedOut
    case refused(FailureKind)
    case unreadableReply
    case cancelled
}

extension RequestFailure {
    /// True when the server says the thing is already gone, which a delete treats as done.
    public var isGone: Bool {
        self == .refused(.notFound)
    }

    public func message(whileTrying action: String) -> String {
        "Couldn't \(action). \(advice)"
    }

    /// Why it failed and what to do next, for a sentence that already says what was tried.
    public var advice: String {
        "\(reason) Try again."
    }

    private var reason: String {
        switch self {
        case .offline:
            return "You seem to be offline."
        case .timedOut:
            return "The server took too long to answer."
        case .refused(let kind):
            return Self.reason(for: kind)
        case .unreadableReply:
            return "Altune sent a reply this app can't read."
        case .cancelled:
            return "The request was cancelled."
        }
    }

    private static func reason(for kind: FailureKind) -> String {
        switch kind {
        case .unauthorized:
            return "Your session has ended. Sign in again."
        case .timeout:
            return "The server took too long to answer."
        case .rateLimited:
            return "Too many requests. Wait a moment."
        case .conflict:
            return "That is not allowed right now."
        case .server:
            return "The server had a problem."
        case .notFound:
            return "It could not be found."
        case .rejected, .unknown:
            return "Something went wrong."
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
