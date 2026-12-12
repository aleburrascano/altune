import AltuneShared

public struct ShownResult: Equatable, Sendable {
    public let resultSignature: String?
    public let provider: String?
    public let confidence: String?

    public init(resultSignature: String?, provider: String?, confidence: String?) {
        self.resultSignature = resultSignature
        self.provider = provider
        self.confidence = confidence
    }
}

public enum AddFailure: Equatable, Sendable {
    case network
    case server
    case rejected

    public init(_ failure: RequestFailure) {
        switch failure {
        case .offline, .timedOut, .refused(.timeout):
            self = .network
        case .refused(.rejected), .refused(.conflict), .refused(.rateLimited):
            self = .rejected
        default:
            self = .server
        }
    }
}

public struct SearchSignals: Sendable {
    public var resultsShown:
        @MainActor @Sendable (_ searchID: String, _ results: [ShownResult]) -> Void
    public var trackCreated: @MainActor @Sendable (_ key: String, _ trackID: String) -> Void
    public var addFailed: @MainActor @Sendable (_ key: String, _ failure: AddFailure) -> Void
    public var retryRequested: @MainActor @Sendable (_ trackID: String) -> Void
    public var typedSearch: @MainActor @Sendable () -> Void
    public var rowShowsAdded: @MainActor @Sendable (_ key: String) -> Void

    public init(
        resultsShown: @escaping @MainActor @Sendable (String, [ShownResult]) -> Void = { _, _ in },
        trackCreated: @escaping @MainActor @Sendable (String, String) -> Void = { _, _ in },
        addFailed: @escaping @MainActor @Sendable (String, AddFailure) -> Void = { _, _ in },
        retryRequested: @escaping @MainActor @Sendable (String) -> Void = { _ in },
        typedSearch: @escaping @MainActor @Sendable () -> Void = {},
        rowShowsAdded: @escaping @MainActor @Sendable (String) -> Void = { _ in }
    ) {
        self.resultsShown = resultsShown
        self.trackCreated = trackCreated
        self.addFailed = addFailed
        self.retryRequested = retryRequested
        self.typedSearch = typedSearch
        self.rowShowsAdded = rowShowsAdded
    }

    public static let silent = SearchSignals()
}
