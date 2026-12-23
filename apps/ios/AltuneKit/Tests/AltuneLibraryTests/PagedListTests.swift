import AltuneLibrary
import AltuneShared
import AltuneTestSupport
import Testing

private struct Row: Identifiable, Equatable {
    let id: Int
}

private actor Pages {
    private(set) var offsets: [Int] = []
    private var replies: [Result<Chunk<Row>, RequestFailure>]
    private var gates: [Int: Gate] = [:]

    init(_ replies: Result<Chunk<Row>, RequestFailure>...) {
        self.replies = replies
    }

    func hold(call: Int) -> Gate {
        let gate = Gate()
        gates[call] = gate
        return gate
    }

    func fetch(_ offset: Int) async throws(RequestFailure) -> Chunk<Row> {
        offsets.append(offset)
        guard !replies.isEmpty else { throw .unreadableReply }
        let reply = replies.removeFirst()
        await gates[offsets.count]?.pass()
        return try reply.get()
    }
}

private func page(_ ids: ClosedRange<Int>, hasMore: Bool) -> Result<Chunk<Row>, RequestFailure> {
    .success(Chunk(items: ids.map(Row.init), hasMore: hasMore))
}

@MainActor
private func makeList(_ pages: Pages) -> PagedList<Row> {
    PagedList { offset throws(RequestFailure) in try await pages.fetch(offset) }
}

@MainActor
private func waitForCalls(_ count: Int, to pages: Pages) async throws {
    while await pages.offsets.count < count {
        try Task.checkCancellation()
        await Task.yield()
    }
}

@Suite(.timeLimit(.minutes(1)))
@MainActor
struct PagedListTests {
    @Test("while a next page loads, neither a second one nor a refresh asks the server")
    func loadingMoreBlocksOthers() async throws {
        let pages = Pages(page(1...2, hasMore: true), page(3...4, hasMore: true))
        let gate = await pages.hold(call: 2)
        let list = makeList(pages)
        await list.load()

        let more = Task { await list.loadMore() }
        try await waitForCalls(2, to: pages)
        #expect(list.isLoadingMore)
        await list.loadMore()
        await list.refresh()
        #expect(await pages.offsets == [0, 2])
        await gate.open()
        await more.value

        #expect(!list.isLoadingMore)
        #expect(list.items.map(\.id) == [1, 2, 3, 4])
    }

    @Test("while a refresh runs, neither a next page nor a second refresh asks the server")
    func refreshBlocksOthers() async throws {
        let pages = Pages(
            page(1...2, hasMore: true), page(5...6, hasMore: true), page(7...7, hasMore: false))
        let gate = await pages.hold(call: 2)
        let list = makeList(pages)
        await list.load()

        let refresh = Task { await list.refresh() }
        try await waitForCalls(2, to: pages)
        #expect(!list.isLoadingMore)
        await list.loadMore()
        await list.refresh()
        #expect(await pages.offsets == [0, 0])
        await gate.open()
        await refresh.value
        #expect(list.items.map(\.id) == [5, 6])

        await list.loadMore()
        #expect(list.items.map(\.id) == [5, 6, 7])
    }

    @Test("a next page that failed stays reported through a refresh, until it is tried again")
    func failureOutlivesRefresh() async throws {
        let pages = Pages(
            page(1...2, hasMore: true), .failure(.offline), page(1...2, hasMore: true),
            page(3...3, hasMore: false))
        let gate = await pages.hold(call: 3)
        let list = makeList(pages)
        await list.load()
        await list.loadMore()
        #expect(list.moreFailure == .offline)

        let refresh = Task { await list.refresh() }
        try await waitForCalls(3, to: pages)
        #expect(list.moreFailure == .offline)
        await gate.open()
        await refresh.value
        #expect(list.moreFailure == .offline)

        await list.loadMore()
        #expect(list.moreFailure == nil)
        #expect(list.items.map(\.id) == [1, 2, 3])
    }

    @Test("a next page that was cancelled reports nothing and can be asked again")
    func cancelledPage() async {
        let pages = Pages(
            page(1...2, hasMore: true), .failure(.cancelled), page(3...3, hasMore: false))
        let list = makeList(pages)
        await list.load()

        await list.loadMore()
        #expect(list.moreFailure == nil)
        #expect(!list.isLoadingMore)

        await list.loadMore()
        #expect(list.items.map(\.id) == [1, 2, 3])
    }

    @Test("loading again forgets the failure, and a next page asked before it changes nothing")
    func loadStartsOver() async throws {
        let pages = Pages(
            page(1...2, hasMore: true), .failure(.offline), page(3...4, hasMore: true),
            page(7...8, hasMore: true), page(9...9, hasMore: false))
        let gate = await pages.hold(call: 3)
        let list = makeList(pages)
        await list.load()
        await list.loadMore()
        #expect(list.moreFailure == .offline)

        let late = Task { await list.loadMore() }
        try await waitForCalls(3, to: pages)
        await list.load()
        #expect(list.moreFailure == nil)
        #expect(!list.isLoadingMore)
        await gate.open()
        await late.value
        #expect(list.items.map(\.id) == [7, 8])

        await list.loadMore()
        #expect(list.items.map(\.id) == [7, 8, 9])
    }
}
