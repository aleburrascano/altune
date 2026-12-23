import AltuneShared

@MainActor
public protocol DetailPageModel: AnyObject {
    var frame: DetailFrame { get }
    func load() async
    func refresh() async -> RequestFailure?
}

extension DetailPageModel {
    public var rows: RowActions {
        frame.rows
    }

    public var resolution: HitResolution {
        frame.resolution
    }

    public func retryLoad() async {
        await resolution.retry()
        await load()
    }

    public func stopPolling() {
        frame.stopPolling()
    }

    package func waitForPollingToEnd() async {
        await frame.waitForPollingToEnd()
    }
}

@MainActor
public final class DetailFrame {
    struct Parts {
        let rows: RowParts
        let clock: any WallClock
    }

    private(set) lazy var rows: RowActions = RowActions(
        parts: parts.rows, setup: search.setup,
        list: RowList(
            originID: { [searchID = target.searchID] in searchID },
            isShown: { true },
            readAfterChange: { [weak self] _ in await self?.owner?.refresh() }))
    private(set) lazy var resolution: HitResolution = HitResolution(
        target: target, search: search, onFound: rows.rowsRead)

    private weak var owner: (any DetailPageModel)?
    private let target: DetailTarget
    private let search: SearchAccess
    private let parts: Parts
    private let poll: Poll

    init(target: DetailTarget, search: SearchAccess, parts: Parts) {
        self.target = target
        self.search = search
        self.parts = parts
        poll = Poll(clock: parts.clock, budget: .acquisition)
    }

    var source: HitSource {
        target.source
    }

    func serve(_ owner: any DetailPageModel) {
        self.owner = owner
    }

    func start(while isAcquiring: @escaping @MainActor @Sendable () -> Bool) {
        poll.start(
            while: isAcquiring,
            refresh: { [weak self] in _ = await self?.owner?.refresh() }
        )
    }

    func stopPolling() {
        poll.stop()
    }

    func waitForPollingToEnd() async {
        await poll.finished()
    }
}
