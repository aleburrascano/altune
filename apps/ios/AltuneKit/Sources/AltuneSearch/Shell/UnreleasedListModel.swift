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
    public private(set) var failure: String?
    private var asking = false
    private var askedByPerson = false
    private var listQuery: String?

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let clock: any WallClock
    @ObservationIgnored private let source: HitSource
    @ObservationIgnored private var pendingPolls = 0
    @ObservationIgnored private var debounceTask: Task<Void, Never>?
    @ObservationIgnored private var fetchTask: Task<Void, Never>?
    @ObservationIgnored private var pollTask: Task<Void, Never>?

    init(target: DetailTarget, feature: SearchFeature) {
        detail = feature.servers.detail
        clock = feature.clock
        source = target.source
        actions = feature.makeRowActions(searchID: target.searchID)
        resolution = HitResolution(target: target, feature: feature)
        actions.onLibraryChange = { [weak self] in await self?.lookAgain() }
    }

    public var rows: [UnreleasedRowValue] {
        (list?.items ?? []).map(UnreleasedRowValue.init)
    }

    public var isLoading: Bool {
        asking && (listQuery != query || askedByPerson)
    }

    public var isPending: Bool {
        list?.isPending == true
    }

    public var isBudgetSpent: Bool {
        isPending && pendingPolls >= UnreleasedQuery.maximumPendingPolls
    }

    public var isStillFinding: Bool {
        isPending && !isBudgetSpent
    }

    public var emptyText: String {
        UnreleasedQuery.emptyText(for: query)
    }

    public func load() async {
        await resolution.loadIfNeeded()
        guard resolution.hit != nil, list == nil else { return }
        await fetch()
    }

    public func edit(_ newText: String) {
        text = newText
        debounceTask?.cancel()
        debounceTask = Task { [weak self, clock] in
            guard await Self.pause(clock, UnreleasedQuery.searchDebounceSeconds) else { return }
            self?.commit(UnreleasedQuery.normalized(newText))
        }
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

    private func lookAgain() async {
        guard !asking else { return }
        await fetch()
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
        await debounceTask?.value
        await fetchTask?.value
    }

    private func commit(_ wanted: String) {
        guard wanted != query, resolution.hit != nil else { return }
        query = wanted
        pendingPolls = 0
        pollTask?.cancel()
        fetchTask?.cancel()
        fetchTask = Task { [weak self] in await self?.fetch() }
    }

    private func fetch() async {
        guard let hit = resolution.hit else { return }
        let asked = query
        asking = true
        do throws(RequestFailure) {
            let found = try await detail.artistUnreleased(
                of: source, artistName: hit.title, matching: asked)
            guard asked == query else { return }
            list = found
            listQuery = asked
            failure = nil
            asking = false
            followPending()
        } catch {
            guard asked == query else { return }
            asking = false
            if error != .cancelled {
                failure = Strings.Search.Unreleased.List.failed(reason: error.reason)
            }
        }
    }

    private func followPending() {
        pollTask?.cancel()
        pollTask = nil
        guard isStillFinding else { return }
        pollTask = Task { [weak self, clock] in
            guard await Self.pause(clock, UnreleasedQuery.pendingPollSeconds) else { return }
            guard let self else { return }
            pendingPolls += 1
            await fetch()
        }
    }

    private static func pause(_ clock: any WallClock, _ seconds: TimeInterval) async -> Bool {
        let deadline = clock.now().addingTimeInterval(seconds)
        guard (try? await clock.sleep(until: deadline)) != nil else { return false }
        return !Task.isCancelled
    }
}
