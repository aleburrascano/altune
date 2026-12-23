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
    @ObservationIgnored private let clock: any WallClock
    @ObservationIgnored private let poll: AcquisitionPoll
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private var commitTask: Task<Void, Never>?
    @ObservationIgnored private var suggestionTask: Task<Void, Never>?
    @ObservationIgnored private var suggestionTickets = ReadTickets()
    @ObservationIgnored private var resultsTask: Task<Void, Never>?
    private var fetchedSuggestions: [Suggestion] = []

    init(search access: SearchAccess, clock: any WallClock, rows: RowParts) {
        self.access = access
        rowParts = rows
        search = access.search
        self.clock = clock
        poll = AcquisitionPoll(clock: clock)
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
        let query = SearchQuery.committable(raw)
        guard SearchQuery.isSearchable(query) else { return }
        signals.typedSearch()
        commit(query)
        await recent.record(query)
        await resultsTask?.value
    }

    public func searchInstead(for query: String) async {
        commit(SearchQuery.committable(query))
        await resultsTask?.value
    }

    public func clear() {
        commit("")
    }

    package func suggestionsSettled() async {
        await suggestionTask?.value
    }

    package func settled() async {
        await commitTask?.finished()
        await suggestionTask?.finished()
        await resultsTask?.finished()
    }

    private func commit(_ query: String) {
        leaveResults()
        commitTask?.cancel()
        suggestionTask?.cancel()
        resultsTask?.cancel()
        poll.stop()
        text = query
        committed = query
        fetchedSuggestions = []
        guard SearchQuery.isSearchable(query) else {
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
        commitTask?.cancel()
        commitTask = Task { [weak self, clock] in
            guard await clock.pause(seconds: SearchQuery.searchDebounceSeconds) else { return }
            self?.commitTypedText()
        }
    }

    private func commitTypedText() {
        let wanted = typed
        guard SearchQuery.commits(typed: wanted, after: committed) else { return }
        let keepText = text
        if SearchQuery.countsAsTyped(wanted) { signals.typedSearch() }
        commit(wanted)
        text = keepText
    }

    private func scheduleSuggestions() {
        suggestionTask?.cancel()
        suggestionTask = nil
        let query = typed
        guard SearchQuery.isSearchable(query) else {
            fetchedSuggestions = []
            return
        }
        suggestionTask = Task { [weak self] in await self?.suggest(query) }
    }

    private func suggest(_ query: String) async {
        guard await clock.pause(seconds: SearchQuery.suggestionDebounceSeconds) else { return }
        signals.suggestRequested()
        let ticket = suggestionTickets.issue(for: query)
        let found = (try? await search.suggest(query)) ?? []
        suggestionTickets.end(ticket)
        guard suggestionTickets.shows(ticket, query: typed, isCancelled: Task.isCancelled) else {
            return
        }
        fetchedSuggestions = found
        if SearchQuery.announces(found) { signals.suggestionsShown() }
    }
}
