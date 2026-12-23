import AltuneShared
import Observation

@MainActor
@Observable
public final class TrackDetailModel {
    @ObservationIgnored public private(set) lazy var rows: RowActions = RowActions(
        feature: feature,
        list: RowList(
            originID: { [searchID = target.searchID] in searchID },
            isShown: { true },
            readAfterChange: { [weak self] _ in await self?.refresh() }))
    @ObservationIgnored public private(set) lazy var resolution: HitResolution = HitResolution(
        target: target, feature: feature, onFound: rows.rowsRead)
    @ObservationIgnored private lazy var related: Loader<HitList> = Loader(
        signals: feature.signals, readCounter: feature.readCounter, work: .refreshRelated,
        about: target.source.reference, onRead: rows.rowsRead
    ) { [detail, source = target.source] (_: HitList?) async throws(RequestFailure) -> HitList in
        try await detail.relatedTracks(of: source)
    }
    public let enrichment: EnrichmentModel
    public let wrongAlbum: WrongAlbumModel
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let poll: AcquisitionPoll
    @ObservationIgnored private let feature: SearchFeature
    @ObservationIgnored private let target: DetailTarget
    @ObservationIgnored private let detail: any DetailServer

    init(target: DetailTarget, feature: SearchFeature) {
        let detail = feature.servers.detail
        self.detail = detail
        self.feature = feature
        self.target = target
        enrichment = EnrichmentModel(
            detail: detail, signals: feature.signals, readCounter: feature.readCounter)
        wrongAlbum = WrongAlbumModel(
            detail: detail, clock: feature.clock, readCounter: feature.readCounter,
            eventID: feature.makeEventID())
        poll = AcquisitionPoll(clock: feature.clock)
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

    public func retryRelated() async {
        await related.load()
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
