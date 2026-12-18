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
    package private(set) var pages: Load<[SearchPage]> = .loading
    public private(set) var hits: [Hit] = []
    public private(set) var morePages = MorePages.idle
    public private(set) var filter = ResultsFilter.all
    public let unreleased: Loader<[UnreleasedHit]>

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private let poll: AcquisitionPoll
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private var isRefreshing = false
    @ObservationIgnored private var queued: [@MainActor (SearchPage) -> Bool] = []
    @ObservationIgnored private var shownFor: SearchID?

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
        let fetch: @Sendable () async throws(RequestFailure) -> [UnreleasedHit] = {
            try await search.unreleased(matching: query)
        }
        unreleased = Loader(signals: signals, work: .refreshResultsUnreleased, about: nil, fetch)
    }

    public var view: SearchView {
        SearchView(query: query, pages: pages)
    }

    package var loadedPages: [SearchPage] {
        pages.value ?? []
    }

    public var firstPage: SearchPage? {
        loadedPages.first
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

    public var chips: [ResultsFilter] {
        let hasUnreleased = unreleased.value?.isEmpty == false
        return hasUnreleased || filter == .unreleased
            ? ResultsFilter.chipOrder + [.unreleased] : ResultsFilter.chipOrder
    }

    public var filteredHits: [Hit] {
        filter.kind.map(hits.ofKind) ?? []
    }

    public var plainResults: [Hit] {
        guard let page = firstPage, page.sections.isEmpty, page.topResult == nil else { return [] }
        return page.results
    }

    public var showsLoadMore: Bool {
        hasMorePages || morePages != .idle
    }

    public var loadMoreTitle: String {
        switch morePages {
        case .loading: Strings.Search.LoadMore.Loading.status
        case .failed: Strings.Search.LoadMore.Retry.action
        case .idle: Strings.Library.LoadMore.action
        }
    }

    public var unreleasedPreview: [UnreleasedHit] {
        Array((unreleased.value ?? []).prefix(ResultsFilter.unreleasedPreviewCount))
    }

    public var hasMoreUnreleased: Bool {
        (unreleased.value ?? []).count > ResultsFilter.unreleasedPreviewCount
    }

    public func pick(_ hit: Hit) -> ResultPick {
        ResultPick(
            hit: hit, position: hits.firstIndex(of: hit) ?? 0, wasTopResult: isTop(hit),
            searchID: firstPage?.searchID, among: hits)
    }

    private func isTop(_ hit: Hit) -> Bool {
        let top = firstPage?.topResult?.resultSignature
        return top != nil && top == hit.resultSignature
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
        show(.loading)
        await loadFirstPage()
    }

    public func loadMore() async {
        guard morePages != .loading, let next = NextPage.after(loadedPages) else { return }
        morePages = .loading
        let finish = signals.pageRequested(firstPage?.searchID)
        do throws(RequestFailure) {
            let page = try await search.search(next.request(query: query))
            show(.loaded(loadedPages + [page]))
            listLoaded()
            morePages = .idle
            finish()
        } catch .cancelled {
            morePages = .idle
        } catch {
            morePages = .failed(Strings.Search.LoadMore.failed(reason: error.reason))
        }
    }

    package func refresh() async {
        guard !isRefreshing, case .loaded(let current) = pages else { return }
        isRefreshing = true
        await lookAgain(at: current)
        isRefreshing = false
        await runQueued()
    }

    private func lookAgain(at current: [SearchPage]) async {
        var fresh: [SearchPage] = []
        var request = NextPage.firstRequest(query: query)
        while fresh.count < current.count {
            do throws(RequestFailure) {
                fresh.append(try await search.search(request))
            } catch {
                signals.report(.refreshResults, about: firstPage?.searchID?.value, error)
                return
            }
            guard let next = NextPage.after(fresh) else { break }
            request = next.request(query: query)
        }
        let loadedMeanwhile = loadedPages.dropFirst(current.count)
        show(.loaded(fresh.count == current.count ? fresh + loadedMeanwhile : fresh))
        listLoaded()
        followAcquisitions()
    }

    package func refresh(after hit: Hit) async {
        let key = hit.saveKey
        async let released: Void = unreleased.refresh()
        await refreshPages { page in page.results.contains { $0.saveKey == key } }
        await released
        followAcquisitions()
    }

    private func refreshDownloadingPages() async {
        await refreshPages { $0.results.anyAcquiring }
    }

    private func refreshPages(where wanted: @escaping @MainActor (SearchPage) -> Bool) async {
        queued.append(wanted)
        guard !isRefreshing else { return }
        await runQueued()
    }

    private func runQueued() async {
        guard !isRefreshing, !queued.isEmpty else { return }
        isRefreshing = true
        defer { isRefreshing = false }
        while !queued.isEmpty, case .loaded(let current) = pages {
            let wanted = queued
            queued = []
            var updated = current
            for index in current.indices where wanted.contains(where: { $0(current[index]) }) {
                guard let request = request(forPageAt: index, of: current) else { continue }
                do throws(RequestFailure) {
                    updated[index] = try await search.search(request)
                } catch {
                    signals.report(.refreshResults, about: firstPage?.searchID?.value, error)
                    queued = []
                    return
                }
            }
            show(.loaded(updated + loadedPages.dropFirst(current.count)))
            listLoaded()
        }
        queued = []
    }

    private func request(forPageAt index: Int, of pages: [SearchPage]) -> SearchRequest? {
        guard index > 0 else { return NextPage.firstRequest(query: query) }
        return NextPage.after(Array(pages.prefix(index)))?.request(query: query)
    }

    package func resumePolling() {
        followAcquisitions()
    }

    public func stopPolling() {
        poll.stop()
    }

    package func waitForPollingToEnd() async {
        await poll.finished()
    }

    private func show(_ shown: Load<[SearchPage]>) {
        pages = shown
        hits = loadedPages.allResults
    }

    private func loadFirstPage() async {
        do throws(RequestFailure) {
            show(.loaded([try await search.search(NextPage.firstRequest(query: query))]))
            listLoaded()
            followAcquisitions()
        } catch .cancelled {
            show(.loading)
        } catch {
            show(.failed(error))
        }
    }

    public func rowAppeared() {
        guard let searchID = firstPage?.searchID, !searchID.value.isEmpty, !hits.isEmpty,
            shownFor != searchID
        else { return }
        shownFor = searchID
        signals.resultsShown(searchID, hits.map { shown($0) })
    }

    private func listLoaded() {
        guard let searchID = firstPage?.searchID, !searchID.value.isEmpty else { return }
        signals.resultsListed(searchID, hits.map { shown($0) })
    }

    private func shown(_ hit: Hit) -> ShownResult {
        ShownResult(
            resultSignature: hit.resultSignature, provider: hit.sources.first?.provider,
            confidence: hit.confidence?.rawValue, externalID: hit.sources.first?.externalID,
            isTop: isTop(hit))
    }

    private func followAcquisitions() {
        poll.start(
            while: { [weak self] in self?.hits.anyAcquiring == true },
            refresh: { [weak self] in await self?.refreshDownloadingPages() }
        )
    }
}
