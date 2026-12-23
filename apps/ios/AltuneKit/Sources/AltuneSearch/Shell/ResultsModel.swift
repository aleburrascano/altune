import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class ResultsModel {
    public let query: String
    @ObservationIgnored private let searched: Query
    private(set) var pages: Load<[SearchPage]> = .loading
    public private(set) var refreshFailure: String?
    @ObservationIgnored private let onRowsRead: @MainActor ([Hit], ReadAsked) -> Void
    private var hits: [Hit] = []
    public private(set) var morePages = MorePages.idle
    public private(set) var filter = ResultsFilter.all
    private let unreleased: Loader<[UnreleasedHit]>

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private let poll: AcquisitionPoll
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private var isLookingAgain = false
    @ObservationIgnored private let reads: ReadQueue
    @ObservationIgnored private let reloads = ReadSite<ReadEnded>()
    @ObservationIgnored private let moreLoads = ReadSite<ReadEnded>()
    @ObservationIgnored private let refreshes = ReadSite<RequestFailure?>()
    @ObservationIgnored private let firstLoads = ReadSite<RequestFailure?>()
    @ObservationIgnored private let pageRefreshes = ReadSite<RequestFailure?>()
    @ObservationIgnored private var shownFor: SearchID?

    init(
        query: Query,
        search: any SearchServer,
        poll: AcquisitionPoll,
        readClock: ReadClock,
        signals: SearchSignals = .silent,
        onRowsRead: @escaping @MainActor ([Hit], ReadAsked) -> Void = { _, _ in },
        onUnreleasedRead: @escaping @MainActor ([UnreleasedHit], ReadAsked) -> Void = { _, _ in }
    ) {
        self.query = query.text
        searched = query
        self.onRowsRead = onRowsRead
        reads = ReadQueue(readClock: readClock)
        self.search = search
        self.poll = poll
        self.signals = signals
        unreleased = Loader(
            signals: signals, readClock: readClock, work: .refreshResultsUnreleased, about: nil,
            onRead: onUnreleasedRead
        ) { (_: [UnreleasedHit]?) async throws(RequestFailure) -> [UnreleasedHit] in
            try await search.unreleased(matching: query.text)
        }
    }

    public var view: SearchView {
        SearchView(pages: pages)
    }

    var loadedPages: [SearchPage] {
        pages.value ?? []
    }

    public var firstPage: SearchPage? {
        loadedPages.first
    }

    private var hasMorePages: Bool {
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

    func start() async {
        async let results: Void = loadFirstPage()
        async let released: Void = unreleased.load()
        _ = await (results, released)
    }

    public func reload() async {
        let before = pages
        show(.loading)
        let ended = await reads.run(at: reloads) { asked in
            await readFirstPage(asked)
            return ReadEnded.read
        }
        show(ended.shown(pages, before: before))
    }

    public func retryUnreleased() async {
        await unreleased.load()
    }

    public func loadMore() async {
        guard morePages.canLoad(after: loadedPages) else { return }
        let before = morePages
        morePages = .loading
        let ended = await reads.run(at: moreLoads) { asked in
            await readNextPage(asked)
            return ReadEnded.read
        }
        morePages = ended.shown(morePages, before: before)
    }

    private func readNextPage(_ asked: ReadAsked) async {
        guard let next = NextPage.after(loadedPages) else {
            morePages = .idle
            return
        }
        let finish = signals.pageRequested(firstPage?.searchID)
        do throws(RequestFailure) {
            let page = try await search.search(next.request(query: searched))
            show(.loaded(loadedPages.adding(page)))
            onRowsRead(page.shownHits, asked)
            listLoaded()
            morePages = .idle
            finish()
        } catch {
            morePages = morePages.after(error)
        }
    }

    func refresh() async {
        guard !isLookingAgain else { return }
        isLookingAgain = true
        defer { isLookingAgain = false }
        async let released = unreleased.refresh()
        let pagesFailure = await reads.run(at: refreshes) { asked in await lookAgain(asked) }
        let failure = FailureMessage.chosen([pagesFailure, await released])
        refreshFailure = FailureMessage.refresh(after: failure, shown: refreshFailure)
    }

    private func lookAgain(_ asked: ReadAsked) async -> RequestFailure? {
        guard let current = pages.refreshable else {
            show(.loading)
            return await readFirstPage(asked)
        }
        var fresh: [SearchPage] = []
        for index in current.indices {
            guard let request = NextPage.request(forPageAt: index, of: fresh, query: searched)
            else { break }
            do throws(RequestFailure) {
                fresh.append(try await search.search(request))
            } catch {
                signals.report(.refreshResults, about: firstPage?.failureSubject, error)
                return error
            }
        }
        showRead(loadedPages.refreshed(with: fresh, asked: current.count))
        onRowsRead(fresh.flatMap(\.shownHits), asked)
        listLoaded()
        followAcquisitions()
        return nil
    }

    @discardableResult
    func refresh(after hit: Hit) async -> RequestFailure? {
        let key = hit.saveKey
        async let released = unreleased.refresh()
        let pagesFailure = await refreshPages(about: key) { $0.shows(key) }
        let failure = FailureMessage.chosen([pagesFailure, await released])
        followAcquisitions()
        return failure
    }

    private func refreshDownloadingPages() async {
        let failure = await refreshPages { $0.isAcquiring }
        refreshFailure = FailureMessage.refresh(after: failure, shown: refreshFailure)
    }

    func stopPolling() {
        poll.stop()
    }

    package func waitForPollingToEnd() async {
        await poll.finished()
    }

    private func show(_ shown: Load<[SearchPage]>) {
        pages = shown
        hits = loadedPages.allResults
    }

    private func showRead(_ read: [SearchPage]) {
        show(.loaded(read))
        morePages = morePages.after(reread: hasMorePages)
    }

    private func loadFirstPage() async {
        _ = await reads.run(at: firstLoads) { asked in await readFirstPage(asked) }
    }

    @discardableResult
    private func readFirstPage(_ asked: ReadAsked) async -> RequestFailure? {
        do throws(RequestFailure) {
            let page = try await search.search(NextPage.firstRequest(query: searched))
            showRead([page])
            onRowsRead(page.shownHits, asked)
            listLoaded()
            followAcquisitions()
            return nil
        } catch {
            if pages.reports(error) {
                signals.report(.refreshResults, about: firstPage?.failureSubject, error)
            }
            show(pages.after(error))
            return error
        }
    }

    public func rowAppeared() {
        guard
            let searchID = ShownReport.due(
                on: firstPage, hits: hits, reported: shownFor)
        else { return }
        shownFor = searchID
        signals.resultsShown(searchID, hits.map(shown))
    }

    private func listLoaded() {
        guard let searchID = firstPage?.searchID else { return }
        signals.resultsListed(searchID, hits.map(shown))
    }

    private func shown(_ hit: Hit) -> ShownResult {
        ShownResult(hit: hit, isTop: isTop(hit))
    }

    func followAcquisitions() {
        poll.start(
            while: { [weak self] in self?.loadedPages.anyAcquiring == true },
            refresh: { [weak self] in await self?.refreshDownloadingPages() }
        )
    }
}

extension ResultsModel {
    @discardableResult
    private func refreshPages(
        about subject: AnyHashable? = nil, where wanted: (SearchPage) -> Bool
    ) async -> RequestFailure? {
        await reads.run(at: pageRefreshes, about: subject) { asked in
            await readPages(where: wanted, asked: asked)
        }
    }

    private func readPages(
        where wanted: (SearchPage) -> Bool, asked: ReadAsked
    ) async -> RequestFailure? {
        guard let current = pages.refreshable else { return nil }
        var updated = current
        var read: [Hit] = []
        for index in current.positions(where: wanted) {
            guard let request = NextPage.request(forPageAt: index, of: current, query: searched)
            else { continue }
            do throws(RequestFailure) {
                updated[index] = try await search.search(request)
                read.append(contentsOf: updated[index].shownHits)
            } catch {
                signals.report(.refreshResults, about: firstPage?.failureSubject, error)
                return error
            }
        }
        showRead(loadedPages.refreshed(with: updated, asked: current.count))
        onRowsRead(read, asked)
        listLoaded()
        return nil
    }
}
