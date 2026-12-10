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

    @ObservationIgnored private let search: any SearchServer

    init(search: any SearchServer) {
        self.search = search
    }

    /// The page to open for `name`, or nil with `failure` saying why there is none.
    public func find(_ name: String) async -> DetailTarget? {
        guard !isSearching else { return nil }
        isSearching = true
        failure = nil
        defer { isSearching = false }
        do throws(RequestFailure) {
            let page = try await search.search(
                SearchRequest(query: name, limit: 1, kinds: Self.kinds))
            guard let hit = page.results.first, let target = DetailTarget(hit: hit) else {
                failure = "Nothing came up for \(name)."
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
