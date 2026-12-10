import AltuneShared
import Foundation
import Observation

/// One page of a list, with the server's word on whether another follows.
public struct Chunk<Item: Sendable>: Sendable {
    public let items: [Item]
    public let hasMore: Bool

    public init(items: [Item], hasMore: Bool) {
        self.items = items
        self.hasMore = hasMore
    }
}

/// A list the server pages through by offset. The order is the server's; this only appends.
@MainActor
@Observable
public final class PagedList<Item: Identifiable & Equatable & Sendable> where Item.ID: Sendable {
    public private(set) var state: Load<[Item]> = .loading
    public private(set) var hasMore = false
    public private(set) var isLoadingMore = false
    /// Why the last "load more" failed; the items already shown stay.
    public private(set) var moreFailure: RequestFailure?

    @ObservationIgnored
    private let fetch: @Sendable (Int) async throws(RequestFailure) -> Chunk<Item>
    @ObservationIgnored private var generation = 0
    @ObservationIgnored private var isRefreshing = false

    public init(_ fetch: @escaping @Sendable (Int) async throws(RequestFailure) -> Chunk<Item>) {
        self.fetch = fetch
    }

    public var items: [Item] {
        state.value ?? []
    }

    public func loadIfNeeded() async {
        guard state.value == nil else { return }
        await load()
    }

    public func load() async {
        generation += 1
        let mine = generation
        state = .loading
        isLoadingMore = false
        isRefreshing = false
        moreFailure = nil
        do throws(RequestFailure) {
            let chunk = try await fetch(0)
            guard mine == generation else { return }
            state = .loaded(chunk.items)
            hasMore = chunk.hasMore
        } catch {
            guard mine == generation else { return }
            state = error == .cancelled ? .loading : .failed(error)
            hasMore = false
        }
    }

    public func loadMore() async {
        guard case .loaded(let shown) = state, hasMore, !isLoadingMore, !isRefreshing else {
            return
        }
        let mine = generation
        isLoadingMore = true
        moreFailure = nil
        defer { if mine == generation { isLoadingMore = false } }
        do throws(RequestFailure) {
            let chunk = try await fetch(shown.count)
            guard mine == generation else { return }
            var known = Set(shown.map(\.id))
            let fresh = chunk.items.filter { known.insert($0.id).inserted }
            state = .loaded(shown + fresh)
            hasMore = chunk.hasMore && !fresh.isEmpty
        } catch {
            guard mine == generation, error != .cancelled else { return }
            moreFailure = error
        }
    }

    /// Reads every page still to come. False when a page failed, so what is shown is only part.
    public func loadAll() async -> Bool {
        if state.value == nil { await load() }
        while state.value != nil, hasMore {
            let before = items.count
            await loadMore()
            if moreFailure != nil || items.count == before { break }
        }
        return state.value != nil && !hasMore
    }

    /// Reads the pages already shown again, quietly. A failure leaves the list as it was.
    public func refresh() async {
        guard case .loaded(let shown) = state else { return await load() }
        guard !isLoadingMore, !isRefreshing else { return }
        isRefreshing = true
        let mine = generation
        defer { if mine == generation { isRefreshing = false } }
        var items: [Item] = []
        var more = true
        do throws(RequestFailure) {
            while more, items.count < max(shown.count, 1) {
                let chunk = try await fetch(items.count)
                guard mine == generation else { return }
                var known = Set(items.map(\.id))
                let fresh = chunk.items.filter { known.insert($0.id).inserted }
                items += fresh
                more = chunk.hasMore && !fresh.isEmpty
            }
        } catch {
            return
        }
        state = .loaded(items)
        hasMore = more
    }

    /// Drops rows the person just deleted, so the list does not wait for a reload.
    public func remove(ids: Set<Item.ID>) {
        guard case .loaded(let shown) = state else { return }
        state = .loaded(shown.filter { !ids.contains($0.id) })
    }
}
