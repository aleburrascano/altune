import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class TopMatchModel {
    package static let kinds: [HitKind] = [.artist, .track]

    public private(set) var isSearching = false
    public private(set) var outcome: TopMatchOutcome?

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private var task: Task<Void, Never>?
    @ObservationIgnored private let reads = ReadQueue()

    init(search: any SearchServer) {
        self.search = search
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

    package func find(_ name: String) async -> TopMatchOutcome {
        guard !isSearching else { return .busy }
        isSearching = true
        outcome = nil
        let found = await reads.run { await lookUp(name) }
        outcome = found
        isSearching = false
        return found
    }

    private func lookUp(_ name: String) async -> TopMatchOutcome {
        let query = SearchQuery.committable(name)
        guard SearchQuery.isSearchable(query) else { return .notSearchable(query) }
        do throws(RequestFailure) {
            let page = try await search.search(
                SearchRequest(query: query, limit: 1, kinds: Self.kinds))
            if Task.isCancelled { return .cancelled }
            return TopMatchOutcome(page: page, name: query)
        } catch {
            return TopMatchOutcome(failure: error, name: query)
        }
    }
}
