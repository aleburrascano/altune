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

public struct SearchSignals: Sendable {
    public var resultsShown:
        @MainActor @Sendable (_ searchID: String, _ results: [ShownResult]) -> Void
    public var saveRequested: @MainActor @Sendable (_ key: String) -> Void
    public var trackCreated: @MainActor @Sendable (_ key: String, _ trackID: String) -> Void
    public var retryRequested: @MainActor @Sendable (_ trackID: String) -> Void
    public var typedSearch: @MainActor @Sendable () -> Void
    public var rowShowsAdded: @MainActor @Sendable (_ key: String) -> Void

    public init(
        resultsShown: @escaping @MainActor @Sendable (String, [ShownResult]) -> Void = { _, _ in },
        saveRequested: @escaping @MainActor @Sendable (String) -> Void = { _ in },
        trackCreated: @escaping @MainActor @Sendable (String, String) -> Void = { _, _ in },
        retryRequested: @escaping @MainActor @Sendable (String) -> Void = { _ in },
        typedSearch: @escaping @MainActor @Sendable () -> Void = {},
        rowShowsAdded: @escaping @MainActor @Sendable (String) -> Void = { _ in }
    ) {
        self.typedSearch = typedSearch
        self.rowShowsAdded = rowShowsAdded
        self.resultsShown = resultsShown
        self.saveRequested = saveRequested
        self.trackCreated = trackCreated
        self.retryRequested = retryRequested
    }

    public static let silent = SearchSignals()
}
