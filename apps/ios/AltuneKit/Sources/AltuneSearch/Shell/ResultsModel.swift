import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class ResultsModel {
    public typealias MorePages = AltuneSearch.MorePages

    public let query: String
    package private(set) var pages: Load<[SearchPage]> = .loading
    public private(set) var refreshFailure: String?
    @ObservationIgnored package var onRowsAsked: (@MainActor () -> RowsShown)?
    public private(set) var hits: [Hit] = []
    public private(set) var morePages = MorePages.idle
    public private(set) var filter = ResultsFilter.all
    public let unreleased: Loader<[UnreleasedHit]>

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private let poll: AcquisitionPoll
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private var isLookingAgain = false
    @ObservationIgnored private let reads = ReadQueue()
    @ObservationIgnored private let pageReads = ReadQueue()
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
        unreleased = Loader(signals: signals, work: .refreshResultsUnreleased, about: nil) {
            () async throws(RequestFailure) -> [UnreleasedHit] in
            try await search.unreleased(matching: query)
        }
    }

    package var waitingReads: Int {
        reads.waiting + pageReads.waiting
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
        ResultsFilter.chips(unreleased: unreleased.value, selected: filter)
    }

    public var noneFoundText: String? {
        filter.noneFoundText(for: filteredHits)
    }

    public var filteredHits: [Hit] {
        filter.hits(from: hits)
    }

    public var plainResults: [Hit] {
        firstPage?.plainResults ?? []
    }

    public var showsLoadMore: Bool {
        morePages.showsButton(hasMorePages: hasMorePages)
    }

    public var loadMoreTitle: String {
        morePages.title
    }

    public func unreleasedView(isPreview: Bool) -> UnreleasedResultsContent {
        UnreleasedResultsContent(unreleased.state, isPreview: isPreview)
    }

    public func pick(_ hit: Hit) -> ResultPick {
        ResultPick(hit, among: hits, on: firstPage)
    }

    private func isTop(_ hit: Hit) -> Bool {
        firstPage?.isTop(hit) == true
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
        guard morePages.canLoad, NextPage.after(loadedPages) != nil else { return }
        morePages = .loading
        await pageReads.run {
            await readNextPage()
            return ReadEnded()
        }
    }

    private func readNextPage() async {
        guard let next = NextPage.after(loadedPages) else {
            morePages = .idle
            return
        }
        let finish = signals.pageRequested(firstPage?.searchID)
        let shown = rowsAsked()
        do throws(RequestFailure) {
            let page = try await search.search(next.request(query: query))
            show(.loaded(loadedPages + [page]))
            shown(page.shownHits)
            listLoaded()
            morePages = .idle
            finish()
        } catch {
            morePages = morePages.after(error)
        }
    }

    public func refresh() async {
        guard !isLookingAgain else { return }
        isLookingAgain = true
        defer { isLookingAgain = false }
        async let released = unreleased.refresh()
        let pagesFailure = await reads.run { await lookAgain() }
        let failure = FailureMessage.chosen([pagesFailure, await released])
        refreshFailure = FailureMessage.refresh(after: failure, shown: refreshFailure)
    }

    private func lookAgain() async -> RequestFailure? {
        guard case .loaded(let current) = pages else {
            show(.loading)
            return await readFirstPage()
        }
        var fresh: [SearchPage] = []
        let shown = rowsAsked()
        for index in current.indices {
            guard let request = NextPage.request(forPageAt: index, of: fresh, query: query)
            else { break }
            do throws(RequestFailure) {
                fresh.append(try await search.search(request))
            } catch {
                signals.report(.refreshResults, about: firstPage?.searchID?.value, error)
                return error
            }
        }
        show(.loaded(loadedPages.refreshed(with: fresh, asked: current.count)))
        shown(fresh.flatMap(\.shownHits))
        listLoaded()
        followAcquisitions()
        return nil
    }

    @discardableResult
    package func refresh(after hit: Hit) async -> RequestFailure? {
        let key = hit.saveKey
        async let released = unreleased.refresh()
        let pagesFailure = await refreshPages { $0.shows(key) }
        let failure = FailureMessage.chosen([pagesFailure, await released])
        followAcquisitions()
        return failure
    }

    private func refreshDownloadingPages() async {
        await refreshPages { $0.isAcquiring }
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

    private func rowsAsked() -> RowsShown {
        guard let onRowsAsked else { return { _ in } }
        return onRowsAsked()
    }

    private func show(_ shown: Load<[SearchPage]>) {
        pages = shown
        hits = loadedPages.allResults
    }

    private func loadFirstPage() async {
        _ = await reads.run { await readFirstPage() }
    }

    @discardableResult
    private func readFirstPage() async -> RequestFailure? {
        let shown = rowsAsked()
        do throws(RequestFailure) {
            let page = try await search.search(NextPage.firstRequest(query: query))
            show(.loaded([page]))
            shown(page.shownHits)
            listLoaded()
            followAcquisitions()
            return nil
        } catch {
            if pages.reports(error) {
                signals.report(.refreshResults, about: firstPage?.searchID?.value, error)
            }
            show(pages.after(error))
            return error
        }
    }

    public func rowAppeared() {
        guard
            let searchID = ShownReport.due(
                on: firstPage, hasHits: !hits.isEmpty, reported: shownFor)
        else { return }
        shownFor = searchID
        signals.resultsShown(searchID, hits.map { shown($0) })
    }

    private func listLoaded() {
        guard let searchID = firstPage?.trackedID else { return }
        signals.resultsListed(searchID, hits.map { shown($0) })
    }

    private func shown(_ hit: Hit) -> ShownResult {
        ShownResult(hit: hit, isTop: isTop(hit))
    }

    private func followAcquisitions() {
        poll.start(
            while: { [weak self] in self?.loadedPages.anyAcquiring == true },
            refresh: { [weak self] in await self?.refreshDownloadingPages() }
        )
    }
}

extension ResultsModel {
    @discardableResult
    private func refreshPages(where wanted: (SearchPage) -> Bool) async -> RequestFailure? {
        await reads.run { await readPages(where: wanted) }
    }

    private func readPages(where wanted: (SearchPage) -> Bool) async -> RequestFailure? {
        guard case .loaded(let current) = pages else { return nil }
        var updated = current
        var read: [Hit] = []
        let shown = rowsAsked()
        for index in current.indices where wanted(current[index]) {
            guard let request = NextPage.request(forPageAt: index, of: current, query: query)
            else { continue }
            do throws(RequestFailure) {
                updated[index] = try await search.search(request)
                read += updated[index].shownHits
            } catch {
                signals.report(.refreshResults, about: firstPage?.searchID?.value, error)
                return error
            }
        }
        show(.loaded(loadedPages.refreshed(with: updated, asked: current.count)))
        shown(read)
        listLoaded()
        return nil
    }
}
