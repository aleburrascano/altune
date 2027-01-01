import AltuneShared

@MainActor
public protocol DetailPageModel: AnyObject {
    var resolution: HitResolution { get }
    func load() async
    func refresh() async -> RequestFailure?
}

extension DetailPageModel {
    public func retryLoad() async {
        await resolution.retry()
        await load()
    }
}

@MainActor
final class DetailFrame {
    typealias Read<Value> =
        @Sendable (_ server: any DetailServer, _ source: HitSource) async throws(RequestFailure)
        -> Value

    struct Parts {
        let rows: RowParts
        let detail: any DetailServer
        let clock: any WallClock
    }

    private(set) lazy var rows: RowActions = RowActions(
        parts: parts.rows, setup: search.setup,
        list: RowList(
            originID: { [searchID = target.searchID] in searchID },
            isShown: { true },
            readAfterChange: { [weak self] _ in await self?.owner?.refresh() }))
    private(set) lazy var resolution: HitResolution = HitResolution(
        target: target, find: find, setup: search.setup, onFound: rows.rowsRead)
    let poll: Poll

    private weak var owner: (any DetailPageModel)?
    private let target: DetailTarget
    private let search: SearchAccess
    private let parts: Parts
    private let find: HitResolution.Find

    init(
        target: DetailTarget,
        search: SearchAccess,
        parts: Parts,
        find: @escaping HitResolution.Find
    ) {
        self.target = target
        self.search = search
        self.parts = parts
        self.find = find
        poll = Poll(clock: parts.clock, budget: .acquisition)
    }

    var source: HitSource {
        target.source
    }

    func serve(_ owner: any DetailPageModel) {
        self.owner = owner
    }

    func loader<Value: ListedHits>(
        _ work: SearchWork, read: @escaping Read<Value>
    ) -> Loader<Value> {
        let server = parts.detail
        let source = target.source
        let rows = rows
        return Loader(
            search.setup,
            report: ReadReport(
                work, about: .source(source),
                onRead: { value, asked in rows.rowsRead(value.hits, asked: asked) }),
            fetch: Fetch { (_: Value?) async throws(RequestFailure) -> Value in
                try await read(server, source)
            })
    }

    func start(following listed: @escaping @MainActor @Sendable () -> [Hit]?) {
        poll.start(
            while: { [weak self] in self?.isAcquiring(listed()) == true },
            refresh: { [weak self] in _ = await self?.owner?.refresh() }
        )
    }

    private func isAcquiring(_ listed: [Hit]?) -> Bool {
        [Hit].keepsPolling(hit: resolution.hit, rows: listed)
    }
}
