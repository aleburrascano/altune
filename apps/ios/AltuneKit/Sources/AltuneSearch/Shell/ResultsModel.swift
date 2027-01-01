import AltuneShared
import Observation

@MainActor
@Observable
public final class ResultsModel {
    public let query: String
    @ObservationIgnored private let searched: Query
    private(set) var found: Load<SearchPage> {
        didSet { hits = found.value?.results ?? [] }
    }
    private var hits: [Hit] = []
    private var refreshAction = RepeatableAction.idle
    @ObservationIgnored private let rows: RowActions
    public private(set) var filter = ResultsFilter.all
    public let unreleased: Loader<[UnreleasedHit]>

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private let poll: Poll
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let reads: ReadQueue
    @ObservationIgnored private let reloads = ReadSite<ReadEnded>()
    @ObservationIgnored private let refreshes = ReadSite<RequestFailure?>()
    @ObservationIgnored private let firstLoads = ReadSite<RequestFailure?>()
    @ObservationIgnored private let pageRefreshes = ReadSite<RequestFailure?>()
    @ObservationIgnored private var shownFor: SearchID?

    init(query: Query, parts: Parts, rows: RowActions) {
        let search = parts.search.search
        self.query = query.text
        searched = query
        found = .loading
        self.rows = rows
        reads = ReadQueue(readCounter: parts.search.setup.counter)
        self.search = search
        poll = parts.poll
        signals = parts.search.setup.signals
        unreleased = Loader(
            parts.search.setup,
            report: ReadReport(
                .refreshResultsUnreleased, about: nil, onRead: rows.rowsRead(unreleased:asked:)),
            fetch: Fetch { (_: [UnreleasedHit]?) async throws(RequestFailure) -> [UnreleasedHit] in
                try await search.unreleased(matching: query)
            })
    }

    public var refreshFailure: String? {
        refreshAction.failure
    }

    public var view: SearchView {
        SearchView(page: found)
    }

    public var page: SearchPage? {
        found.value
    }

    public var announcement: String {
        view.announcement(count: hits.count)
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
        page?.plainResults ?? []
    }

    public var unreleasedPreview: UnreleasedResultsContent {
        UnreleasedResultsContent(previewOf: unreleased.state)
    }

    public var unreleasedList: UnreleasedResultsContent {
        UnreleasedResultsContent(listOf: unreleased.state)
    }

    public func pick(_ hit: Hit) -> ResultPick {
        ResultPick(hit, among: hits, on: page)
    }

    private func isTop(_ hit: Hit) -> Bool {
        page?.isTop(hit) == true
    }

    public func select(_ filter: ResultsFilter) {
        self.filter = filter
    }

    func start() async {
        async let results: Void = loadFind()
        async let released: Void = unreleased.load()
        _ = await (results, released)
    }

    public func reload() async {
        let before = found
        found = .loading
        let ended = await reads.run(at: reloads) { asked in
            await readFind(asked)
            return ReadEnded.read
        }
        found = ended.shown(found, before: before)
    }

    func refresh() async {
        guard !refreshAction.isRunning else { return }
        refreshAction = refreshAction.started
        async let released = unreleased.refresh()
        let findFailure = await reads.run(at: refreshes) { asked in await lookAgain(asked) }
        showRefresh(FailureMessage.chosen([findFailure, await released]))
        refreshAction = refreshAction.ended
    }

    private func showRefresh(_ failure: RequestFailure?) {
        refreshAction = refreshAction.showing(
            FailureMessage.refresh(after: failure, shown: refreshFailure))
    }

    private func lookAgain(_ asked: ReadAsked) async -> RequestFailure? {
        guard found.refreshable != nil else {
            found = .loading
            return await readFind(asked)
        }
        let failure = await readShown(asked)
        if failure == nil { followAcquisitions() }
        return failure
    }

    @discardableResult
    func refresh(after hit: Hit) async -> RequestFailure? {
        let key = hit.saveKey
        async let released = unreleased.refresh()
        let findFailure = await refreshFind(about: key) { $0.shows(key) }
        let failure = FailureMessage.chosen([findFailure, await released])
        followAcquisitions()
        return failure
    }

    private func refreshDownloadingFind() async {
        showRefresh(await refreshFind { $0.isAcquiring })
    }

    package func waitForPollingToEnd() async {
        await poll.finished()
    }

    private func loadFind() async {
        _ = await reads.run(at: firstLoads) { asked in await readFind(asked) }
    }

    @discardableResult
    private func readFind(_ asked: ReadAsked) async -> RequestFailure? {
        do throws(RequestFailure) {
            show(try await search.search(SearchRequest(query: searched)), asked: asked)
            followAcquisitions()
            return nil
        } catch {
            if found.reports(error) {
                signals.report(.refreshResults, about: page?.failureSubject, error)
            }
            found = found.after(error)
            return error
        }
    }

    private func readShown(_ asked: ReadAsked) async -> RequestFailure? {
        do throws(RequestFailure) {
            show(try await search.search(SearchRequest(query: searched)), asked: asked)
            return nil
        } catch {
            signals.report(.refreshResults, about: page?.failureSubject, error)
            return error
        }
    }

    private func show(_ read: SearchPage, asked: ReadAsked) {
        found = .loaded(read)
        rows.rowsRead(read.shownHits, asked: asked)
        listLoaded()
    }

    public func rowAppeared() {
        guard
            let searchID = ShownReport.due(
                on: page, hits: hits, reported: shownFor)
        else { return }
        shownFor = searchID
        signals.resultsShown(searchID, hits.map(shown))
    }

    private func listLoaded() {
        guard let searchID = page?.searchID else { return }
        signals.resultsListed(searchID, hits.map(shown))
    }

    private func shown(_ hit: Hit) -> ShownResult {
        ShownResult(hit: hit, isTop: isTop(hit))
    }

    func followAcquisitions() {
        poll.start(
            while: { [weak self] in self?.page?.isAcquiring == true },
            refresh: { [weak self] in await self?.refreshDownloadingFind() }
        )
    }
}

extension ResultsModel {
    struct Parts {
        let search: SearchAccess
        let poll: Poll
    }

    @discardableResult
    private func refreshFind(
        about subject: AnyHashable? = nil, where wanted: (SearchPage) -> Bool
    ) async -> RequestFailure? {
        await reads.run(at: pageRefreshes, about: subject) { asked in
            guard let current = found.refreshable, wanted(current) else { return nil }
            return await readShown(asked)
        }
    }
}
