import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class TopMatchModel {
    public private(set) var isSearching = false
    private var outcome: TopMatchOutcome?

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private var task: Task<Void, Never>?
    @ObservationIgnored private let reads: ReadQueue
    @ObservationIgnored private let finds = ReadSite<TopMatchOutcome>()

    init(search access: SearchAccess) {
        search = access.search
        reads = ReadQueue(readCounter: access.setup.counter)
    }

    public var match: DetailTarget? {
        outcome?.match
    }

    public var failure: String? {
        outcome?.failure
    }

    public var missing: String? {
        outcome?.missing
    }

    public func explore(_ name: String) {
        guard task == nil else { return }
        task = Task { [weak self] in
            guard let self else { return }
            _ = await find(name)
            if !Task.isCancelled { task = nil }
        }
    }

    public func cancel() {
        task?.cancel()
        task = nil
    }

    package func settled() async {
        await task?.value
    }

    private func find(_ name: String) async -> TopMatchOutcome {
        guard !isSearching else { return .busy }
        isSearching = true
        outcome = nil
        let found = await reads.run(at: finds) { _ in await lookUp(name) }
        outcome = found
        isSearching = false
        return found
    }

    private func lookUp(_ name: String) async -> TopMatchOutcome {
        guard let query = SearchQuery.query(name) else { return .notSearchable(name) }
        do throws(RequestFailure) {
            let page = try await search.search(NextPage.topMatchRequest(query: query))
            return TopMatchOutcome(page: page, name: query.text, isCancelled: Task.isCancelled)
        } catch {
            return TopMatchOutcome(failure: error, name: query.text)
        }
    }
}
