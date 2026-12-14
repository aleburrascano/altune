import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class ResultsModel {
    public enum MorePages: Equatable, Sendable {
        case idle
        case loading
        case failed(String)
    }

    public let query: String
    public private(set) var pages: Load<[SearchPage]> = .loading
    public private(set) var morePages = MorePages.idle
    public private(set) var filter = ResultsFilter.all
    public let unreleased: Loader<[UnreleasedHit]>

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private let poll: AcquisitionPoll
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private var isRefreshing = false
    @ObservationIgnored private var shownFor: String?
    @ObservationIgnored private var listedFor: String?
    @ObservationIgnored private var listedCount = 0

    init(
        query: String,
        search: any SearchServer,
        poll: AcquisitionPoll,
        signals: SearchSignals = .silent
    ) {
        self.query = query
        self.search = search
        self.poll = poll
        self.signals = signals
        unreleased = Loader { [search] () async throws(RequestFailure) -> [UnreleasedHit] in
            try await search.unreleased(matching: query)
        }
    }

    public var view: SearchView {
        SearchView(query: query, pages: pages)
    }

    public var loadedPages: [SearchPage] {
        pages.value ?? []
    }

    public var firstPage: SearchPage? {
        loadedPages.first
    }

    public var hits: [Hit] {
        loadedPages.allResults
    }

    public var hasMorePages: Bool {
        NextPage.after(loadedPages) != nil
    }

    public var correction: Correction? {
        Correction(page: firstPage)
    }

    public var announcement: String {
        view.announcement(count: hits.count, isPartial: firstPage?.isPartial == true)
    }

    public var unreleasedPreviewCount: Int {
        ResultsFilter.unreleasedPreviewCount
    }

    public func select(_ filter: ResultsFilter) {
        self.filter = filter
    }

    public func start() async {
        async let results: Void = loadFirstPage()
        async let released: Void = unreleased.load()
        _ = await (results, released)
    }

    public func reload() async {
        pages = .loading
        await loadFirstPage()
    }

    public func loadMore() async {
        guard morePages != .loading, let next = NextPage.after(loadedPages) else { return }
        morePages = .loading
        let finish = signals.pageRequested(firstPage?.searchID)
        do throws(RequestFailure) {
            let page = try await search.search(next.request(query: query))
            pages = .loaded(loadedPages + [page])
            morePages = .idle
            finish()
        } catch .cancelled {
            morePages = .idle
        } catch {
            morePages = .failed(Strings.Search.LoadMore.failed(reason: error.reason))
        }
    }

    public func refresh() async {
        guard !isRefreshing, case .loaded(let current) = pages else { return }
        isRefreshing = true
        defer { isRefreshing = false }
        var fresh: [SearchPage] = []
        var request = NextPage.firstRequest(query: query)
        while fresh.count < current.count {
            guard let page = try? await search.search(request) else { return }
            fresh.append(page)
            guard let next = NextPage.after(fresh) else { break }
            request = next.request(query: query)
        }
        pages = .loaded(fresh)
        followAcquisitions()
    }

    public func resumePolling() {
        followAcquisitions()
    }

    public func stopPolling() {
        poll.stop()
    }

    public func waitForPollingToEnd() async {
        await poll.finished()
    }

    private func loadFirstPage() async {
        do throws(RequestFailure) {
            pages = .loaded([try await search.search(NextPage.firstRequest(query: query))])
            followAcquisitions()
        } catch .cancelled {
            pages = .loading
        } catch {
            pages = .failed(error)
        }
    }

    public func rowAppeared() {
        guard let searchID = firstPage?.searchID, !searchID.isEmpty, !hits.isEmpty else { return }
        let all = hits
        guard all.count != listedCount || listedFor != searchID else { return }
        listedFor = searchID
        listedCount = all.count
        let listed = all.map { shown($0) }
        signals.resultsListed(searchID, listed)
        guard shownFor != searchID else { return }
        shownFor = searchID
        signals.resultsShown(searchID, listed)
    }

    private func shown(_ hit: Hit) -> ShownResult {
        let top = firstPage?.topResult?.resultSignature
        return ShownResult(
            resultSignature: hit.resultSignature, provider: hit.sources.first?.provider,
            confidence: hit.confidence?.rawValue, externalID: hit.sources.first?.externalID,
            isTop: top != nil && top == hit.resultSignature)
    }

    private func followAcquisitions() {
        poll.start(
            while: { [weak self] in self?.hits.anyAcquiring == true },
            refresh: { [weak self] in await self?.refresh() }
        )
    }
}
