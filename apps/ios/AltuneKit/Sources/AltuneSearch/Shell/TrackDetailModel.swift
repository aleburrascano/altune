import AltuneShared
import Observation

@MainActor
@Observable
public final class TrackDetailModel: DetailPageModel {
    public let rows: RowActions
    public let resolution: HitResolution
    public let related: Loader<HitList>
    public let enrichment: EnrichmentModel
    public let wrongAlbum: WrongAlbumModel
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let frame: DetailFrame

    init(frame: DetailFrame, detail: DetailAccess, wrongAlbum: WrongAlbumModel) {
        self.frame = frame
        rows = frame.rows
        resolution = frame.resolution
        self.wrongAlbum = wrongAlbum
        enrichment = EnrichmentModel(detail: detail)
        related = frame.loader(.refreshRelated) { server, source throws(RequestFailure) in
            try await server.relatedTracks(of: source)
        }
        frame.serve(self)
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
        frame.poll.stop()
    }

    package func waitForPollingToEnd() async {
        await frame.poll.finished()
    }

    private func followAcquisitions() {
        frame.start(following: { [weak self] in self?.related.value?.items })
    }
}
