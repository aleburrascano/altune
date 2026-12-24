import AltuneShared
import AltuneStrings
import Foundation
import Observation

@MainActor
@Observable
public final class UnreleasedListModel: DetailPageModel {
    public let rows: RowActions
    public let resolution: HitResolution
    public private(set) var text = ""
    private var query = ""
    private var list: UnreleasedList?
    private var personAction = RepeatableAction.idle
    private var pendingPolls = 0
    private var listQuery: String?

    @ObservationIgnored private let frame: DetailFrame
    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let readCounter: ReadCounter
    @ObservationIgnored private let source: HitSource
    @ObservationIgnored private let edits: Debounce
    @ObservationIgnored private var fetchTask: Task<Void, Never>?
    @ObservationIgnored private let pendingLook: Poll
    @ObservationIgnored private var fetchWaiters: [CheckedContinuation<Void, Never>] = []
    private var tickets = NewestReadTickets()
    @ObservationIgnored private var newestFailure: RequestFailure?

    init(frame: DetailFrame, detail access: DetailAccess, clock: any WallClock) {
        self.frame = frame
        rows = frame.rows
        resolution = frame.resolution
        detail = access.detail
        pendingLook = Poll(clock: clock, budget: .pendingUnreleased)
        edits = Debounce(clock: clock, seconds: UnreleasedQuery.searchDebounceSeconds)
        readCounter = access.setup.counter
        source = frame.source
        frame.serve(self)
    }

    public var view: UnreleasedListView {
        UnreleasedListView(list: list, rows: rowValues) { reading in
            reading.action = RepeatableAction(isRunning: isLoading, failure: personAction.failure)
            reading.emptyText = emptyText
            reading.follow = follow
        }
    }

    private var rowValues: [UnreleasedRowValue] {
        (list?.items ?? []).map(rows.unreleasedRow)
    }

    private var asking: Bool {
        tickets.isReading
    }

    private var isLoading: Bool {
        UnreleasedQuery.showsLoading(
            isAsking: asking, showsOther: UnreleasedQuery.isOther(listQuery, than: query),
            askedByPerson: personAction.isRunning)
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
        lookWhilePending()
    }

    public func edit(_ newText: String) {
        text = newText
        edits.run { [weak self] in self?.commit(UnreleasedQuery.normalized(newText)) }
    }

    public func retry() async {
        guard !personAction.isRunning else { return }
        personAction = personAction.showing(nil)
        await fetchForPerson()
    }

    public func checkAgain() async {
        guard !personAction.isRunning else { return }
        pendingPolls = 0
        await fetchForPerson()
    }

    @discardableResult
    public func refresh() async -> RequestFailure? {
        await readsEnded()
        return await fetch()
    }

    package func readsEnded() async {
        while asking { await withCheckedContinuation { fetchWaiters.append($0) } }
    }

    private func fetchForPerson() async {
        personAction = personAction.started
        await refresh()
        personAction = personAction.ended
    }

    public func stop() {
        edits.cancel()
        fetchTask?.cancel()
        pendingLook.stop()
        fetchTask = nil
    }

    package func settled() async {
        await edits.settled()
        await fetchTask?.finished()
    }

    private func commit(_ wanted: String) {
        guard UnreleasedQuery.commits(wanted, over: query, hasArtist: resolution.hit != nil) else {
            return
        }
        query = wanted
        pendingPolls = 0
        pendingLook.stop()
        fetchTask?.cancel()
        fetchTask = Task { [weak self] in await self?.fetch() }
    }

    @discardableResult
    private func fetch() async -> RequestFailure? {
        guard let hit = resolution.hit else { return nil }
        let ticket = tickets.issue(for: query)
        return await readCounter.read { asked in await answer(hit, ticket: ticket, asked: asked) }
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
        await Result(asking: { () async throws(RequestFailure) in
            try await detail.artistUnreleased(of: source, artistName: hit.title, matching: asked)
        })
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
            personAction = personAction.showing(found.unservedText)
            rows.rowsRead(unreleased: found.items, asked: asked)
            followPending()
        } catch {
            newestFailure = error
            personAction = personAction.showing(
                FailureMessage.shown(
                    after: error, shown: personAction.failure,
                    Strings.Search.Unreleased.List.failed(reason:)))
        }
    }

    private func fetchEnded() {
        let done = fetchWaiters
        fetchWaiters = []
        for waiter in done { waiter.resume() }
    }

    private func followPending() {
        pendingLook.stop()
        lookWhilePending()
    }

    private func lookWhilePending() {
        pendingLook.start(
            while: { [weak self] in self?.isStillFinding == true },
            refresh: { [weak self] in await self?.lookAgain() })
    }

    private func lookAgain() async {
        pendingPolls += 1
        await readsEnded()
        guard !Task.isCancelled else { return }
        await fetch()
    }
}
