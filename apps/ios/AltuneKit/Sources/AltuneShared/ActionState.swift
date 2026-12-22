public enum ActionState<Failure: Equatable & Sendable>: Equatable, Sendable {
    case idle
    case running
    case failed(Failure)
}

extension ActionState {
    public init(endedWith failure: Failure?) {
        self = failure.map(Self.failed) ?? .idle
    }

    public var isRunning: Bool {
        self == .running
    }

    public var failure: Failure? {
        guard case .failed(let failure) = self else { return nil }
        return failure
    }
}
