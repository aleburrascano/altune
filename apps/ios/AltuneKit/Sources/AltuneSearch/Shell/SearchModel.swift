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
            originID: { [weak self] in self?.results?.firstPage?.searchID },
            isShown: { [weak self] in self?.results != nil },
            readAfterChange: { [weak self] hit in await self?.results?.refresh(after: hit) }))

    @ObservationIgnored private let access: SearchAccess
    @ObservationIgnored private let rowParts: RowParts
    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private let poll: Poll
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let commits: Debounce
    @ObservationIgnored private let suggestionWait: Debounce
    @ObservationIgnored private var suggestionTickets = NewestReadTickets()
    @ObservationIgnored private var resultsTask: Task<Void, Never>?
    private var fetchedSuggestions: [Suggestion] = []

    init(search access: SearchAccess, clock: any WallClock, rows: RowParts) {
        self.access = access
        rowParts = rows
        search = access.search
        poll = Poll(clock: clock, budget: .acquisition)
        commits = Debounce(clock: clock, seconds: SearchQuery.searchDebounceSeconds)
        suggestionWait = Debounce(clock: clock, seconds: SearchQuery.suggestionDebounceSeconds)
        signals = access.setup.signals
        recent = RecentSearchesModel(search: access)
    }

    var typed: String {
        SearchQuery.committable(text)
    }

    public var hint: String? {
        SearchQuery.hint(for: typed)
    }

    public var suggestions: [Suggestion] {
        SearchQuery.suggestions(fetchedSuggestions, typed: typed, committed: committed)
    }

    public var pane: DiscoverPane {
        DiscoverPane(suggestions: suggestions, hasResults: results != nil)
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

    public func pick(suggestion text: String, at position: Int) async {
        signals.suggestionPicked(position)
        await submit(text)
    }

    public func pick(recent entry: HistoryEntry) async {
        await submit(entry.query)
    }

    private func leaveResults() {
        guard let searchID = results?.firstPage?.searchID else { return }
        signals.searchLeft(searchID)
    }

    public func edit(_ newText: String) {
        text = newText
        scheduleCommit()
        scheduleSuggestions()
    }

    public func submit(_ raw: String) async {
        guard let query = SearchQuery.query(raw) else { return }
        signals.typedSearch()
        commit(query)
        await recent.record(query)
        await resultsTask?.value
    }

    public func searchInstead(for query: String) async {
        let shown = SearchQuery.committable(query)
        commit(SearchQuery.query(shown))
        text = shown
        committed = shown
        await resultsTask?.value
    }

    public func clear() {
        commit(nil)
    }

    package func suggestionsSettled() async {
        await suggestionWait.settled()
    }

    package func settled() async {
        await commits.settled()
        await suggestionWait.settled()
        await resultsTask?.finished()
    }

    private func commit(_ query: Query?) {
        leaveResults()
        commits.cancel()
        suggestionWait.cancel()
        resultsTask?.cancel()
        poll.stop()
        text = SearchQuery.text(of: query)
        committed = text
        fetchedSuggestions = []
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

    private func scheduleSuggestions() {
        suggestionWait.cancel()
        guard let query = SearchQuery.query(typed) else { return clearSuggestions() }
        suggestionWait.run { [weak self] in await self?.suggest(query) }
    }

    private func clearSuggestions() {
        fetchedSuggestions = []
    }

    private func suggest(_ query: Query) async {
        signals.suggestRequested()
        let ticket = suggestionTickets.issue(for: query.text)
        let found = (try? await search.suggest(query)) ?? []
        suggestionTickets.end()
        guard suggestionTickets.shows(ticket, query: typed, isCancelled: Task.isCancelled) else {
            return
        }
        fetchedSuggestions = found
        if SearchQuery.announces(found) { signals.suggestionsShown() }
    }
}
