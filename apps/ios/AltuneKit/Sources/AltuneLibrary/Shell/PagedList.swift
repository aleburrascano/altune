import AltuneShared
import Foundation
import Observation

public struct Chunk<Item: Sendable>: Sendable {
    public let items: [Item]
    public let hasMore: Bool

    public init(items: [Item], hasMore: Bool) {
        self.items = items
        self.hasMore = hasMore
    }
}

private enum PageWork {
    case idle
    case loadingMore
    case refreshing(after: RequestFailure?)
    case failed(RequestFailure)

    init(endedWith failure: RequestFailure?) {
        self = failure.map(Self.failed) ?? .idle
    }

    var isLoadingMore: Bool {
        if case .loadingMore = self { true } else { false }
    }

    var isRunning: Bool {
        switch self {
        case .loadingMore, .refreshing: true
        case .idle, .failed: false
        }
    }

    var failure: RequestFailure? {
        switch self {
        case .failed(let failure): failure
        case .refreshing(let failure): failure
        case .idle, .loadingMore: nil
        }
    }
}

@MainActor
@Observable
public final class PagedList<Item: Identifiable & Equatable & Sendable> where Item.ID: Sendable {
    public private(set) var state: Load<[Item]> = .loading
    public private(set) var hasMore = false
    private var work = PageWork.idle

    @ObservationIgnored public var onNextPage: NextPageSignal?
    @ObservationIgnored
    private let fetch: @Sendable (Int) async throws(RequestFailure) -> Chunk<Item>
    @ObservationIgnored private var generation = 0

    public init(_ fetch: @escaping @Sendable (Int) async throws(RequestFailure) -> Chunk<Item>) {
        self.fetch = fetch
    }

    public var isLoadingMore: Bool { work.isLoadingMore }
    public var moreFailure: RequestFailure? { work.failure }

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
        work = .idle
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
        await loadNext(reported: true)
    }

    private func loadNext(reported: Bool) async {
        guard case .loaded(let shown) = state, hasMore, !work.isRunning else { return }
        let mine = generation
        work = .loadingMore
        let finish = reported ? onNextPage?() : nil
        do throws(RequestFailure) {
            let chunk = try await fetch(shown.count)
            guard mine == generation else { return }
            var known = Set(shown.map(\.id))
            let fresh = chunk.items.filter { known.insert($0.id).inserted }
            state = .loaded(shown + fresh)
            hasMore = chunk.hasMore && !fresh.isEmpty
            work = .idle
            finish?()
        } catch {
            guard mine == generation else { return }
            work = error == .cancelled ? .idle : .failed(error)
        }
    }

    public func loadAll() async -> Bool {
        if state.value == nil { await load() }
        while state.value != nil, hasMore {
            let before = items.count
            await loadNext(reported: false)
            if moreFailure != nil || items.count == before { break }
        }
        return state.value != nil && !hasMore
    }

    public func refresh() async {
        guard case .loaded(let shown) = state else { return await load() }
        guard !work.isRunning else { return }
        let failure = work.failure
        work = .refreshing(after: failure)
        let mine = generation
        defer { if mine == generation { work = PageWork(endedWith: failure) } }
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

    public func remove(ids: Set<Item.ID>) {
        guard case .loaded(let shown) = state else { return }
        state = .loaded(shown.filter { !ids.contains($0.id) })
    }
}
