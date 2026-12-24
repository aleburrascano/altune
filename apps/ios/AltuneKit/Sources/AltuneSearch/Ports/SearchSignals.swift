import AltuneShared

public typealias SignalFinish = @MainActor @Sendable () -> Void

public typealias FailureSignal =
    @MainActor @Sendable (_ work: SearchWork, _ about: FailureSubject?, _ failure: RequestFailure)
    -> Void

public struct SearchSignals: Sendable {
    public var resultsShown:
        @MainActor @Sendable (_ searchID: SearchID, _ results: [ShownResult]) -> Void
    public var trackCreated: @MainActor @Sendable (_ key: SaveKey, _ trackID: TrackID) -> Void
    public var addFailed: @MainActor @Sendable (_ key: SaveKey, _ failure: AddFailure) -> Void
    public var retryRequested: @MainActor @Sendable (_ trackID: TrackID) -> Void
    public var typedSearch: @MainActor @Sendable () -> Void
    public var rowShowsAdded: @MainActor @Sendable (_ key: SaveKey) -> Void
    public var suggestRequested: @MainActor @Sendable () -> Void
    public var suggestionsShown: @MainActor @Sendable () -> Void
    public var suggestionPicked: @MainActor @Sendable (_ position: Int) -> Void
    public var searchLeft: @MainActor @Sendable (_ searchID: SearchID) -> Void
    public var pageRequested: @MainActor @Sendable (_ searchID: SearchID?) -> SignalFinish
    public var historyRead: @MainActor @Sendable (_ reappeared: Int, _ afterClear: Bool) -> Void
    public var rowShowsBusy: @MainActor @Sendable (_ key: SaveKey) -> Void
    public var resultsListed:
        @MainActor @Sendable (_ searchID: SearchID, _ results: [ShownResult]) -> Void
    public var resultAdded: @MainActor @Sendable (_ hit: Hit, _ searchID: SearchID) -> Void
    public var failed: FailureSignal

    public init(_ fill: (inout SearchSignals) -> Void = { _ in }) {
        resultsShown = { _, _ in }
        trackCreated = { _, _ in }
        addFailed = { _, _ in }
        retryRequested = { _ in }
        typedSearch = {}
        rowShowsAdded = { _ in }
        suggestRequested = {}
        suggestionsShown = {}
        suggestionPicked = { _ in }
        searchLeft = { _ in }
        pageRequested = { _ in {} }
        historyRead = { _, _ in }
        rowShowsBusy = { _ in }
        resultsListed = { _, _ in }
        resultAdded = { _, _ in }
        failed = { _, _, _ in }
        fill(&self)
    }

    public static let silent = SearchSignals()
}

extension SearchSignals {
    @MainActor
    func report(_ work: SearchWork, about: FailureSubject? = nil, _ failure: RequestFailure) {
        guard failure.isReported else { return }
        failed(work, about, failure)
    }
}
