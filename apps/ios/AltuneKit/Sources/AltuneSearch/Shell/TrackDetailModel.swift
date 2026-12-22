import AltuneShared
import Observation

@MainActor
@Observable
public final class TrackDetailModel {
    @ObservationIgnored public private(set) lazy var rows: RowActions = RowActions(
        feature: feature,
        list: RowList(
            originID: { [searchID = resolution.target.searchID] in searchID },
            isShown: { true },
            readAfterChange: { [weak self] _ in await self?.refresh() }))
    public let resolution: HitResolution
    public let related: Loader<HitList>
    public let enrichment: EnrichmentModel
    public let wrongAlbum: WrongAlbumModel
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let poll: AcquisitionPoll
    @ObservationIgnored private let feature: SearchFeature

    init(target: DetailTarget, feature: SearchFeature) {
        let detail = feature.servers.detail
        let source = target.source
        self.feature = feature
        resolution = HitResolution(target: target, feature: feature)
        related = Loader(
            signals: feature.signals, readClock: feature.readClock, work: .refreshRelated,
            about: source.reference
        ) {
            () async throws(RequestFailure) -> HitList in
            try await detail.relatedTracks(of: source)
        }
        enrichment = EnrichmentModel(
            detail: detail, signals: feature.signals, readClock: feature.readClock)
        wrongAlbum = WrongAlbumModel(
            detail: detail, clock: feature.clock, readClock: feature.readClock,
            eventID: feature.makeEventID())
        poll = AcquisitionPoll(clock: feature.clock)
        resolution.onFound = { [rows] hit, asked in rows.rowsRead([hit], asked: asked) }
        related.onRead = { [rows] list, asked in rows.rowsRead(list.items, asked: asked) }
    }

    public var relatedView: ListView {
        related.state.listView
    }

    public func load() async {
        async let favorites: Void = rows.loadFavorites()
        await resolution.loadIfNeeded()
        if let hit = resolution.hit {
            async let extras: Void = enrichment.load(for: hit)
            await related.loadIfNeeded()
            await extras
        }
        await favorites
        followAcquisitions()
    }

    public func retryLoad() async {
        await resolution.retry()
        await load()
    }

    @discardableResult
    public func refresh() async -> RequestFailure? {
        let found = await resolution.load()
        let read = await related.refresh()
        let failure = FailureMessage.chosen([found, read])
        refreshFailure = FailureMessage.refresh(after: failure, shown: refreshFailure)
        followAcquisitions()
        return failure
    }

    public func stopPolling() {
        poll.stop()
    }

    package func waitForPollingToEnd() async {
        await poll.finished()
    }

    private func followAcquisitions() {
        poll.start(
            while: { [weak self] in self?.isAcquiring == true },
            refresh: { [weak self] in await self?.refresh() }
        )
    }

    private var isAcquiring: Bool {
        DetailPolling.keepsPolling(hit: resolution.hit, rows: related.value?.items)
    }
}
