import AltuneShared
import AltuneStrings
import Foundation
import Observation

@MainActor
@Observable
public final class UnreleasedListModel {
    public let resolution: HitResolution
    public let actions: RowActions
    public private(set) var text = ""
    public private(set) var query = ""
    public private(set) var list: UnreleasedList?
    private var failure: String?
    private var reading = 0
    package private(set) var pendingPolls = 0
    private var askedByPerson = false
    private var listQuery: String?

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let clock: any WallClock
    @ObservationIgnored private let source: HitSource
    @ObservationIgnored private var debounceTask: Task<Void, Never>?
    @ObservationIgnored private var fetchTask: Task<Void, Never>?
    @ObservationIgnored private var pollTask: Task<Void, Never>?
    @ObservationIgnored private var fetchWaiters: [CheckedContinuation<Void, Never>] = []
    @ObservationIgnored private var latestRead = 0
    @ObservationIgnored private var newestFailure: RequestFailure?

    init(target: DetailTarget, feature: SearchFeature) {
        detail = feature.servers.detail
        clock = feature.clock
        source = target.source
        actions = feature.makeRowActions(searchID: target.searchID)
        resolution = HitResolution(target: target, feature: feature)
        actions.onLibraryChange = { [weak self] _ in
            guard let self else { return nil }
            return await lookAgain()
        }
    }

    public var view: UnreleasedListView {
        UnreleasedListView(
            list: list, rows: rows, failure: failure, isAsking: isLoading, emptyText: emptyText,
            follow: follow)
    }

    private var rows: [UnreleasedRowValue] {
        (list?.items ?? []).map(actions.unreleasedRow)
    }

    private var asking: Bool {
        reading > 0
    }

    private var isLoading: Bool {
        UnreleasedQuery.showsLoading(
            isAsking: asking, shownQuery: listQuery, query: query, askedByPerson: askedByPerson)
    }

    private var isPending: Bool {
        list?.isPending == true
    }

    private var follow: PendingFollow {
        PendingFollow(isPending: isPending, polls: pendingPolls)
    }

    private var isStillFinding: Bool {
        follow == .finding
    }

    private var emptyText: String {
        UnreleasedQuery.emptyText(for: query)
    }

    public func load() async {
        await resolution.loadIfNeeded()
        guard resolution.hit != nil else { return }
        guard list != nil else {
            await fetch()
            return
        }
        commit(UnreleasedQuery.normalized(text))
        if fetchTask == nil, listQuery != query { await fetch() }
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
        guard !asking else { return }
        failure = nil
        await fetchForPerson()
    }

    public func checkAgain() async {
        guard !asking else { return }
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
        await fetch()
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
        guard wanted != query, resolution.hit != nil else { return }
        query = wanted
        pendingPolls = 0
        pollTask?.cancel()
        fetchTask?.cancel()
        fetchTask = Task { [weak self] in await self?.fetch() }
    }

    @discardableResult
    private func fetch() async -> RequestFailure? {
        guard let hit = resolution.hit else { return nil }
        let asked = query
        latestRead += 1
        let ticket = latestRead
        reading += 1
        let answer = await read(hit, matching: asked)
        reading -= 1
        let isNewest = ticket == latestRead && asked == query
        if isNewest { show(answer, for: asked) }
        fetchEnded()
        guard isNewest else {
            guard asked == query else { return .cancelled }
            await readsEnded()
            return newestFailure
        }
        return newestFailure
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

    private func show(_ answer: Result<UnreleasedList, RequestFailure>, for asked: String) {
        switch answer {
        case .success(let found):
            newestFailure = nil
            list = found
            listQuery = asked
            failure = found.isServed ? nil : Strings.Search.Unreleased.Unavailable.failed
            actions.rowsRead(unreleased: found.items)
            followPending()
        case .failure(let error):
            newestFailure = error
            guard
                let text = FailureMessage.text(
                    error, Strings.Search.Unreleased.List.failed(reason:))
            else { return }
            failure = text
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
