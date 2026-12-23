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

    init(search: any SearchServer, readCounter: ReadCounter) {
        self.search = search
        reads = ReadQueue(readCounter: readCounter)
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
        let query = SearchQuery.committable(name)
        guard SearchQuery.isSearchable(query) else { return .notSearchable(query) }
        do throws(RequestFailure) {
            let page = try await search.search(NextPage.topMatchRequest(query: query))
            return TopMatchOutcome(page: page, name: query, isCancelled: Task.isCancelled)
        } catch {
            return TopMatchOutcome(failure: error, name: query)
        }
    }
}
