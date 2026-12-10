import AltuneShared
import Observation

/// Finds the page an artist's name leads to: one search for an artist or a track, and the first
/// hit is the match. The search is not saved to the person's history.
@MainActor
@Observable
public final class TopMatchModel {
    public static let kinds: [HitKind] = [.artist, .track]

    public private(set) var isSearching = false
    public private(set) var failure: String?
    /// Said, as on the web, when the search found nothing. It is not a failure.
    public private(set) var missing: String?
    /// The page the last `explore` found, for the screen to open.
    public private(set) var match: DetailTarget?

    @ObservationIgnored private let search: any SearchServer
    @ObservationIgnored private var task: Task<Void, Never>?

    init(search: any SearchServer) {
        self.search = search
    }

    /// Searches for `name` and sets `match` to the page found, unless `cancel()` came first.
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

    /// Stops a search in flight, such as when the person leaves the page: nothing opens after.
    public func cancel() {
        task?.cancel()
        task = nil
    }

    /// The page to open for `name`, or nil with `failure` or `missing` saying why there is none.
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
                missing = "Nothing found for \(name)."
                return nil
            }
            return target
        } catch .cancelled {
            return nil
        } catch {
            failure = error.message(whileTrying: "search for \(name)")
            return nil
        }
    }
}
