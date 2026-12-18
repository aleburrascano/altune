import AltuneShared

package struct ShownResult: Equatable, Sendable {
    public let resultSignature: String?
    public let provider: String?
    package let confidence: String?
    package let externalID: String?
    package let isTop: Bool

    package init(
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

package enum AddFailure: Equatable, Sendable {
    case network
    case server
    case rejected
    case cancelled

    package init(_ failure: RequestFailure) {
        switch failure {
        case .offline, .timedOut, .refused(.timeout):
            self = .network
        case .refused(.rejected), .refused(.conflict), .refused(.rateLimited):
            self = .rejected
        case .cancelled:
            self = .cancelled
        case .refused(.server), .refused(.unauthorized), .refused(.notFound), .refused(.unknown),
            .unreadableReply:
            self = .server
        }
    }
}

package enum SearchWork: String, Equatable, Sendable {
    case recordSearch = "record_search"
    case readHistory = "read_history"
    case refreshResults = "refresh_results"
    case refreshResultsUnreleased = "refresh_results_unreleased"
    case refreshHit = "refresh_hit"
    case refreshRelated = "refresh_related"
    case refreshAlbumTracks = "refresh_album_tracks"
    case refreshAlbumLibrary = "refresh_album_library"
    case refreshArtistContent = "refresh_artist_content"
    case refreshArtistUnreleased = "refresh_artist_unreleased"
    case refreshArtistLibrary = "refresh_artist_library"
    case readFavorites = "read_favorites"
    case readYear = "read_year"
    case readGuests = "read_guests"
    case saveAllTrack = "save_all_track"

    package var isWrite: Bool {
        self == .recordSearch || self == .saveAllTrack
    }
}

package typealias SignalFinish = @MainActor @Sendable () -> Void
package typealias FailureSignal =
    @MainActor @Sendable (_ work: SearchWork, _ about: String?, _ failure: RequestFailure) -> Void

public struct SearchSignals: Sendable {
    package var resultsShown:
        @MainActor @Sendable (_ searchID: String, _ results: [ShownResult]) -> Void
    package var trackCreated: @MainActor @Sendable (_ key: String, _ trackID: String) -> Void
    package var addFailed: @MainActor @Sendable (_ key: String, _ failure: AddFailure) -> Void
    package var retryRequested: @MainActor @Sendable (_ trackID: String) -> Void
    package var typedSearch: @MainActor @Sendable () -> Void
    package var rowShowsAdded: @MainActor @Sendable (_ key: String) -> Void
    package var suggestRequested: @MainActor @Sendable () -> Void
    package var suggestionsShown: @MainActor @Sendable () -> Void
    public var suggestionPicked: @MainActor @Sendable (_ position: Int) -> Void
    package var searchLeft: @MainActor @Sendable (_ searchID: String) -> Void
    package var pageRequested: @MainActor @Sendable (_ searchID: String?) -> SignalFinish
    package var historyRead: @MainActor @Sendable (_ reappeared: Int, _ afterClear: Bool) -> Void
    package var rowShowsBusy: @MainActor @Sendable (_ key: String) -> Void
    package var resultsListed:
        @MainActor @Sendable (_ searchID: String, _ results: [ShownResult]) -> Void
    package var resultAdded: @MainActor @Sendable (_ hit: Hit, _ searchID: String) -> Void
    package var failed: FailureSignal

    package init(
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
        resultAdded: @escaping @MainActor @Sendable (Hit, String) -> Void = { _, _ in },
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
