import AltuneShared

public typealias SignalFinish = @MainActor @Sendable () -> Void

public typealias FailureSignal =
    @MainActor @Sendable (_ work: SearchWork, _ about: FailureSubject?, _ failure: RequestFailure)
    -> Void

public struct SearchSignals: Sendable {
    package var resultsShown:
        @MainActor @Sendable (_ searchID: SearchID, _ results: [ShownResult]) -> Void
    package var trackCreated: @MainActor @Sendable (_ key: SaveKey, _ trackID: TrackID) -> Void
    package var addFailed: @MainActor @Sendable (_ key: SaveKey, _ failure: AddFailure) -> Void
    package var retryRequested: @MainActor @Sendable (_ trackID: TrackID) -> Void
    package var typedSearch: @MainActor @Sendable () -> Void
    package var rowShowsAdded: @MainActor @Sendable (_ key: SaveKey) -> Void
    package var suggestRequested: @MainActor @Sendable () -> Void
    package var suggestionsShown: @MainActor @Sendable () -> Void
    public var suggestionPicked: @MainActor @Sendable (_ position: Int) -> Void
    package var searchLeft: @MainActor @Sendable (_ searchID: SearchID) -> Void
    package var pageRequested: @MainActor @Sendable (_ searchID: SearchID?) -> SignalFinish
    package var historyRead: @MainActor @Sendable (_ reappeared: Int, _ afterClear: Bool) -> Void
    package var rowShowsBusy: @MainActor @Sendable (_ key: SaveKey) -> Void
    package var resultsListed:
        @MainActor @Sendable (_ searchID: SearchID, _ results: [ShownResult]) -> Void
    package var resultAdded: @MainActor @Sendable (_ hit: Hit, _ searchID: SearchID) -> Void
    package var failed: FailureSignal

    public init(
        resultsShown: @escaping @MainActor @Sendable (SearchID, [ShownResult]) -> Void = { _, _ in
        },
        trackCreated: @escaping @MainActor @Sendable (SaveKey, TrackID) -> Void = { _, _ in },
        addFailed: @escaping @MainActor @Sendable (SaveKey, AddFailure) -> Void = { _, _ in },
        retryRequested: @escaping @MainActor @Sendable (TrackID) -> Void = { _ in },
        typedSearch: @escaping @MainActor @Sendable () -> Void = {},
        rowShowsAdded: @escaping @MainActor @Sendable (SaveKey) -> Void = { _ in },
        suggestRequested: @escaping @MainActor @Sendable () -> Void = {},
        suggestionsShown: @escaping @MainActor @Sendable () -> Void = {},
        suggestionPicked: @escaping @MainActor @Sendable (Int) -> Void = { _ in },
        searchLeft: @escaping @MainActor @Sendable (SearchID) -> Void = { _ in },
        pageRequested: @escaping @MainActor @Sendable (SearchID?) -> SignalFinish = { _ in {} },
        historyRead: @escaping @MainActor @Sendable (Int, Bool) -> Void = { _, _ in },
        rowShowsBusy: @escaping @MainActor @Sendable (SaveKey) -> Void = { _ in },
        resultsListed: @escaping @MainActor @Sendable (SearchID, [ShownResult]) -> Void = { _, _ in
        },
        resultAdded: @escaping @MainActor @Sendable (Hit, SearchID) -> Void = { _, _ in },
        failed: @escaping FailureSignal = { _, _, _ in }
    ) {
        self.failed = failed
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
