import AltuneShared
import Foundation
import Observation

@MainActor
@Observable
public final class SearchModel {
    public private(set) var text = ""
    private var committed = ""
    public private(set) var results: ResultsModel?
    public let recent: RecentSearchesModel
    @ObservationIgnored public private(set) lazy var rows: RowActions = RowActions(
        parts: rowParts, setup: access.setup,
        list: RowList(
            originID: { [weak self] in self?.results?.page?.searchID },
            isShown: { [weak self] in self?.results != nil },
            readAfterChange: { [weak self] hit in await self?.results?.refresh(after: hit) }))

    @ObservationIgnored private let access: SearchAccess
    @ObservationIgnored private let rowParts: RowParts
    @ObservationIgnored private let poll: Poll
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let commits: Debounce
    @ObservationIgnored private var resultsTask: Task<Void, Never>?

    init(search access: SearchAccess, clock: any WallClock, rows: RowParts) {
        self.access = access
        rowParts = rows
        poll = Poll(clock: clock, budget: .acquisition)
        commits = Debounce(clock: clock, seconds: SearchQuery.searchDebounceSeconds)
        signals = access.setup.signals
        recent = RecentSearchesModel(search: access)
    }

    var typed: String {
        SearchQuery.committable(text)
    }

    public var hint: String? {
        SearchQuery.hint(for: typed)
    }

    public var pane: DiscoverPane {
        DiscoverPane(hasResults: results != nil)
    }

    public func refresh() async {
        guard let results else { return await recent.load() }
        await results.refresh()
    }

    public func appear() async {
        results?.followAcquisitions()
        async let history: Void = recent.load()
        async let favorites: Void = rows.loadFavorites()
        _ = await (history, favorites)
    }

    public func disappear() {
        poll.stop()
        leaveResults()
    }

    public func pick(recent entry: HistoryEntry) async {
        await submit(entry.query)
    }

    private func leaveResults() {
        guard let searchID = results?.page?.searchID else { return }
        signals.searchLeft(searchID)
    }

    public func edit(_ newText: String) {
        text = newText
        scheduleCommit()
    }

    public func submit(_ raw: String) async {
        guard let query = SearchQuery.query(raw) else { return }
        signals.typedSearch()
        commit(query)
        await recent.record(query)
        await resultsTask?.value
    }

    public func clear() {
        commit(nil)
    }

    package func settled() async {
        await commits.settled()
        await resultsTask?.finished()
    }

    private func commit(_ query: Query?) {
        leaveResults()
        commits.cancel()
        resultsTask?.cancel()
        poll.stop()
        text = SearchQuery.text(of: query)
        committed = text
        guard let query else {
            results = nil
            resultsTask = nil
            return
        }
        let model = ResultsModel(
            query: query, parts: ResultsModel.Parts(search: access, poll: poll), rows: rows)
        results = model
        resultsTask = Task { await model.start() }
    }

    private func scheduleCommit() {
        commits.run { [weak self] in self?.commitTypedText() }
    }

    private func commitTypedText() {
        let wanted = typed
        guard SearchQuery.commits(typed: wanted, after: committed) else { return }
        let keepText = text
        if SearchQuery.countsAsTyped(wanted) { signals.typedSearch() }
        commit(SearchQuery.query(wanted))
        text = keepText
    }
}
