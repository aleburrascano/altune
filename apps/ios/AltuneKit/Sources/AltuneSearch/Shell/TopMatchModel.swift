import AltuneShared
import AltuneStrings
import Observation

public enum TopMatchOutcome: Equatable, Sendable {
    case found(DetailTarget)
    case noMatch(String)
    case failed(String)
    case cancelled
    case busy
}

@MainActor
@Observable
public final class TopMatchModel {
    package static let kinds: [HitKind] = [.artist, .track]

    public private(set) var isSearching = false
    public private(set) var outcome: TopMatchOutcome?

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private var task: Task<Void, Never>?

    init(search: any SearchServer) {
        self.search = search
    }

    public var match: DetailTarget? {
        guard case .found(let target) = outcome else { return nil }
        return target
    }

    public var failure: String? {
        guard case .failed(let message) = outcome else { return nil }
        return message
    }

    public var missing: String? {
        guard case .noMatch(let message) = outcome else { return nil }
        return message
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
        let found = await lookUp(name)
        outcome = found
        isSearching = false
        return found
    }

    private func lookUp(_ name: String) async -> TopMatchOutcome {
        let query = SearchQuery.committable(name)
        guard SearchQuery.isSearchable(query) else {
            return .noMatch(Strings.Search.TopMatch.NoMatch.empty(name: query))
        }
        do throws(RequestFailure) {
            let page = try await search.search(
                SearchRequest(query: query, limit: 1, kinds: Self.kinds))
            if Task.isCancelled { return .cancelled }
            guard let hit = page.results.first,
                let target = DetailTarget(hit: hit, searchID: page.searchID)
            else {
                return .noMatch(Strings.Search.TopMatch.NoMatch.empty(name: query))
            }
            return .found(target)
        } catch .cancelled {
            return .cancelled
        } catch {
            return .failed(Strings.Search.TopMatch.failed(name: query, reason: error.reason))
        }
    }
}
