import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class TopMatchModel {
    public static let kinds: [HitKind] = [.artist, .track]

    public private(set) var isSearching = false
    public private(set) var failure: String?
    public private(set) var missing: String?
    public private(set) var match: DetailTarget?

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private var task: Task<Void, Never>?

    init(search: any SearchServer) {
        self.search = search
    }

    public func explore(_ name: String) {
        guard task == nil else { return }
        match = nil
        task = Task { [weak self] in
            guard let self else { return }
            let target = await find(name)
            if !Task.isCancelled {
                match = target
                task = nil
            }
        }
    }

    public func cancel() {
        task?.cancel()
        task = nil
    }

    public func find(_ name: String) async -> DetailTarget? {
        guard !isSearching else { return nil }
        isSearching = true
        failure = nil
        missing = nil
        defer { isSearching = false }
        do throws(RequestFailure) {
            let page = try await search.search(
                SearchRequest(query: name, limit: 1, kinds: Self.kinds))
            if Task.isCancelled { return nil }
            guard let hit = page.results.first,
                let target = DetailTarget(hit: hit, searchID: page.searchID)
            else {
                missing = Strings.Search.TopMatch.NoMatch.empty(name: name)
                return nil
            }
            return target
        } catch .cancelled {
            return nil
        } catch {
            failure = Strings.Search.TopMatch.failed(name: name, reason: error.reason)
            return nil
        }
    }
}
