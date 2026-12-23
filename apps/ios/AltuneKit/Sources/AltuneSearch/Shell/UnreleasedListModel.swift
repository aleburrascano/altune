import AltuneShared
import AltuneStrings
import Foundation
import Observation

@MainActor
@Observable
public final class UnreleasedListModel {
    public let resolution: HitResolution
    @ObservationIgnored public private(set) lazy var actions: RowActions = RowActions(
        feature: feature,
        list: RowList(
            originID: { [searchID = resolution.target.searchID] in searchID },
            isShown: { true },
            readAfterChange: { [weak self] _ in await self?.lookAgain() }))
    public private(set) var text = ""
    private var query = ""
    private var list: UnreleasedList?
    private var failure: String?
    private var pendingPolls = 0
    private var askedByPerson = false
    private var listQuery: String?

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let clock: any WallClock
    @ObservationIgnored private let readClock: ReadClock
    @ObservationIgnored private let source: HitSource
    @ObservationIgnored private let feature: SearchFeature
    @ObservationIgnored private var debounceTask: Task<Void, Never>?
    @ObservationIgnored private var fetchTask: Task<Void, Never>?
    @ObservationIgnored private var pollTask: Task<Void, Never>?
    @ObservationIgnored private var fetchWaiters: [CheckedContinuation<Void, Never>] = []
    private var tickets = ReadTickets()
    @ObservationIgnored private var newestFailure: RequestFailure?

    init(target: DetailTarget, feature: SearchFeature) {
        detail = feature.servers.detail
        clock = feature.clock
        readClock = feature.readClock
        source = target.source
        self.feature = feature
        resolution = HitResolution(target: target, feature: feature)
    }

    public var view: UnreleasedListView {
        UnreleasedListView(list: list, rows: rows) { reading in
            reading.failure = failure
            reading.isAsking = isLoading
            reading.emptyText = emptyText
            reading.follow = follow
        }
    }

    private var rows: [UnreleasedRowValue] {
        (list?.items ?? []).map(actions.unreleasedRow)
    }

    private var asking: Bool {
        tickets.isReading
    }

    private var isLoading: Bool {
        UnreleasedQuery.showsLoading(
            isAsking: asking, showsOther: UnreleasedQuery.isOther(listQuery, than: query),
            askedByPerson: askedByPerson)
    }

    private var isPending: Bool {
        list?.isPending == true
    }

    private var follow: PendingFollow {
        PendingFollow(isPending: isPending, polls: pendingPolls)
    }

    private var isStillFinding: Bool {
        follow.isFinding
    }

    private var emptyText: String {
        UnreleasedQuery.emptyText(for: query)
    }

    public func load() async {
        await resolution.loadIfNeeded()
        let step = UnreleasedLoad(hasArtist: resolution.hit != nil, hasList: list != nil)
        if step.readsFirst { await fetch() }
        guard step.goesOn else { return }
        commit(UnreleasedQuery.normalized(text))
        if UnreleasedQuery.needsRead(isReading: fetchTask != nil, shown: listQuery, query: query) {
            await fetch()
        }
        if pollTask == nil { followPending() }
    }

    public func edit(_ newText: String) {
        text = newText
        debounceTask?.cancel()
        debounceTask = Task { [weak self, clock] in
            guard await clock.pause(seconds: UnreleasedQuery.searchDebounceSeconds) else { return }
            self?.commit(UnreleasedQuery.normalized(newText))
        }
    }

    public func retryLoad() async {
        await resolution.retry()
        await load()
    }

    public func retry() async {
        guard !askedByPerson else { return }
        failure = nil
        await fetchForPerson()
    }

    public func checkAgain() async {
        guard !askedByPerson else { return }
        pendingPolls = 0
        await fetchForPerson()
    }

    public func refresh() async {
        await lookAgain()
    }

    @discardableResult
    private func lookAgain() async -> RequestFailure? {
        await readsEnded()
        return await fetch()
    }

    package func readsEnded() async {
        while asking { await withCheckedContinuation { fetchWaiters.append($0) } }
    }

    private func fetchForPerson() async {
        askedByPerson = true
        defer { askedByPerson = false }
        await lookAgain()
    }

    public func stop() {
        debounceTask?.cancel()
        fetchTask?.cancel()
        pollTask?.cancel()
        debounceTask = nil
        fetchTask = nil
        pollTask = nil
    }

    package func settled() async {
        await debounceTask?.finished()
        await fetchTask?.finished()
    }

    private func commit(_ wanted: String) {
        guard UnreleasedQuery.commits(wanted, over: query, hasArtist: resolution.hit != nil) else {
            return
        }
        query = wanted
        pendingPolls = 0
        pollTask?.cancel()
        fetchTask?.cancel()
        fetchTask = Task { [weak self] in await self?.fetch() }
    }

    @discardableResult
    private func fetch() async -> RequestFailure? {
        guard let hit = resolution.hit else { return nil }
        let ticket = tickets.issue(for: query)
        return await readClock.read { asked in await answer(hit, ticket: ticket, asked: asked) }
    }

    private func answer(_ hit: Hit, ticket: ReadTicket, asked: ReadAsked) async -> RequestFailure? {
        let answer = await read(hit, matching: ticket.query)
        tickets.end()
        let isNewest = tickets.isNewest(ticket, query: query)
        if isNewest { show(answer, for: ticket.query, asked: asked) }
        fetchEnded()
        if tickets.waitsForNewest(ticket, query: query) { await readsEnded() }
        return tickets.failure(of: ticket, query: query, newest: newestFailure)
    }

    private func read(
        _ hit: Hit, matching asked: String
    ) async -> Result<UnreleasedList, RequestFailure> {
        do throws(RequestFailure) {
            return .success(
                try await detail.artistUnreleased(
                    of: source, artistName: hit.title, matching: asked))
        } catch {
            return .failure(error)
        }
    }

    private func show(
        _ answer: Result<UnreleasedList, RequestFailure>,
        for query: String,
        asked: ReadAsked
    ) {
        do throws(RequestFailure) {
            let found = try answer.get()
            newestFailure = nil
            list = found
            listQuery = query
            failure = found.unservedText
            actions.rowsRead(unreleased: found.items, asked: asked)
            followPending()
        } catch {
            newestFailure = error
            failure = FailureMessage.shown(
                after: error, shown: failure, Strings.Search.Unreleased.List.failed(reason:))
        }
    }

    private func fetchEnded() {
        let done = fetchWaiters
        fetchWaiters = []
        for waiter in done { waiter.resume() }
    }

    private func followPending() {
        pollTask?.cancel()
        pollTask = nil
        guard isStillFinding else { return }
        pollTask = Task { [weak self, clock] in
            guard await clock.pause(seconds: UnreleasedQuery.pendingPollSeconds) else { return }
            guard let self else { return }
            pendingPolls += 1
            await readsEnded()
            guard !Task.isCancelled else { return }
            await fetch()
        }
    }
}
