import AltuneShared

package typealias SignalFinish = @MainActor @Sendable () -> Void

package typealias FailureSignal =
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
    package var suggestionPicked: @MainActor @Sendable (_ position: Int) -> Void
    package var searchLeft: @MainActor @Sendable (_ searchID: SearchID) -> Void
    package var pageRequested: @MainActor @Sendable (_ searchID: SearchID?) -> SignalFinish
    package var historyRead: @MainActor @Sendable (_ reappeared: Int, _ afterClear: Bool) -> Void
    package var rowShowsBusy: @MainActor @Sendable (_ key: SaveKey) -> Void
    package var resultsListed:
        @MainActor @Sendable (_ searchID: SearchID, _ results: [ShownResult]) -> Void
    package var resultAdded: @MainActor @Sendable (_ hit: Hit, _ searchID: SearchID) -> Void
    package var failed: FailureSignal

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
