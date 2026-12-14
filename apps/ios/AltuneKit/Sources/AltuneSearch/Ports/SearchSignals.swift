import AltuneShared

public struct ShownResult: Equatable, Sendable {
    public let resultSignature: String?
    public let provider: String?
    public let confidence: String?
    public let externalID: String?
    public let isTop: Bool

    public init(
        resultSignature: String?,
        provider: String?,
        confidence: String?,
        externalID: String? = nil,
        isTop: Bool = false
    ) {
        self.resultSignature = resultSignature
        self.provider = provider
        self.confidence = confidence
        self.externalID = externalID
        self.isTop = isTop
    }
}

public enum AddFailure: Equatable, Sendable {
    case network
    case server
    case rejected
    case cancelled

    public init(_ failure: RequestFailure) {
        switch failure {
        case .offline, .timedOut, .refused(.timeout):
            self = .network
        case .refused(.rejected), .refused(.conflict), .refused(.rateLimited):
            self = .rejected
        case .cancelled:
            self = .cancelled
        default:
            self = .server
        }
    }
}

public typealias SignalFinish = @MainActor @Sendable () -> Void

public struct SearchSignals: Sendable {
    public var resultsShown:
        @MainActor @Sendable (_ searchID: String, _ results: [ShownResult]) -> Void
    public var trackCreated: @MainActor @Sendable (_ key: String, _ trackID: String) -> Void
    public var addFailed: @MainActor @Sendable (_ key: String, _ failure: AddFailure) -> Void
    public var retryRequested: @MainActor @Sendable (_ trackID: String) -> Void
    public var typedSearch: @MainActor @Sendable () -> Void
    public var rowShowsAdded: @MainActor @Sendable (_ key: String) -> Void
    public var suggestRequested: @MainActor @Sendable () -> Void
    public var suggestionsShown: @MainActor @Sendable () -> Void
    public var suggestionPicked: @MainActor @Sendable (_ position: Int) -> Void
    public var searchLeft: @MainActor @Sendable (_ searchID: String) -> Void
    public var pageRequested: @MainActor @Sendable (_ searchID: String?) -> SignalFinish
    public var historyRead: @MainActor @Sendable (_ reappeared: Int, _ afterClear: Bool) -> Void
    public var rowShowsBusy: @MainActor @Sendable (_ key: String) -> Void
    public var resultsListed:
        @MainActor @Sendable (_ searchID: String, _ results: [ShownResult]) -> Void
    public var resultAdded: @MainActor @Sendable (_ hit: Hit, _ searchID: String) -> Void

    public init(
        resultsShown: @escaping @MainActor @Sendable (String, [ShownResult]) -> Void = { _, _ in },
        trackCreated: @escaping @MainActor @Sendable (String, String) -> Void = { _, _ in },
        addFailed: @escaping @MainActor @Sendable (String, AddFailure) -> Void = { _, _ in },
        retryRequested: @escaping @MainActor @Sendable (String) -> Void = { _ in },
        typedSearch: @escaping @MainActor @Sendable () -> Void = {},
        rowShowsAdded: @escaping @MainActor @Sendable (String) -> Void = { _ in },
        suggestRequested: @escaping @MainActor @Sendable () -> Void = {},
        suggestionsShown: @escaping @MainActor @Sendable () -> Void = {},
        suggestionPicked: @escaping @MainActor @Sendable (Int) -> Void = { _ in },
        searchLeft: @escaping @MainActor @Sendable (String) -> Void = { _ in },
        pageRequested: @escaping @MainActor @Sendable (String?) -> SignalFinish = { _ in {} },
        historyRead: @escaping @MainActor @Sendable (Int, Bool) -> Void = { _, _ in },
        rowShowsBusy: @escaping @MainActor @Sendable (String) -> Void = { _ in },
        resultsListed: @escaping @MainActor @Sendable (String, [ShownResult]) -> Void = { _, _ in },
        resultAdded: @escaping @MainActor @Sendable (Hit, String) -> Void = { _, _ in }
    ) {
        self.rowShowsBusy = rowShowsBusy
        self.resultsListed = resultsListed
        self.resultAdded = resultAdded
        self.resultsShown = resultsShown
        self.trackCreated = trackCreated
        self.addFailed = addFailed
        self.retryRequested = retryRequested
        self.typedSearch = typedSearch
        self.rowShowsAdded = rowShowsAdded
        self.suggestRequested = suggestRequested
        self.suggestionsShown = suggestionsShown
        self.suggestionPicked = suggestionPicked
        self.searchLeft = searchLeft
        self.pageRequested = pageRequested
        self.historyRead = historyRead
    }

    public static let silent = SearchSignals()
}
