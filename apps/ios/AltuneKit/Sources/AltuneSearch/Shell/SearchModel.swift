import AltuneShared
import Foundation
import Observation

@MainActor
@Observable
public final class SearchModel {
    package static let suggestionDebounceSeconds: TimeInterval = 0.12

    public private(set) var text = ""
    package private(set) var committed = ""
    public private(set) var results: ResultsModel?
    public let recent: RecentSearchesModel
    @ObservationIgnored public private(set) lazy var rows: RowActions = RowActions(
        feature: feature,
        list: RowList(
            originID: { [weak self] in self?.results?.firstPage?.searchID },
            isShown: { [weak self] in self?.results != nil },
            readAfterChange: { [weak self] hit in await self?.results?.refresh(after: hit) }))

    @ObservationIgnored private let feature: SearchFeature

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private let clock: any WallClock
    @ObservationIgnored private let poll: AcquisitionPoll
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let readClock: ReadClock
    @ObservationIgnored private var commitTask: Task<Void, Never>?
    @ObservationIgnored private var suggestionTask: Task<Void, Never>?
    @ObservationIgnored private var suggestionTickets = ReadTickets()
    @ObservationIgnored private var resultsTask: Task<Void, Never>?
    private var fetchedSuggestions: [Suggestion] = []

    init(feature: SearchFeature) {
        self.feature = feature
        search = feature.servers.search
        clock = feature.clock
        poll = AcquisitionPoll(clock: feature.clock)
        signals = feature.signals
        readClock = feature.readClock
        recent = RecentSearchesModel(
            search: feature.servers.search, readClock: feature.readClock, signals: feature.signals)
    }

    package var typed: String {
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
        results?.stopPolling()
        leaveResults()
    }

    public func suggestionPicked(at position: Int) {
        signals.suggestionPicked(position)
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
        results?.stopPolling()
        text = query
        committed = query
        fetchedSuggestions = []
        guard SearchQuery.isSearchable(query) else {
            results = nil
            resultsTask = nil
            return
        }
        let model = ResultsModel(
            query: query, search: search, poll: poll, readClock: readClock, signals: signals)
        model.onRowsRead = { [rows] hits, asked in rows.rowsRead(hits, asked: asked) }
        model.unreleased.onRead = { [rows] hits, asked in
            rows.rowsRead(unreleased: hits, asked: asked)
        }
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
        guard await clock.pause(seconds: Self.suggestionDebounceSeconds) else { return }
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
