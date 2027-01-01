import AltuneShared
import Observation

@MainActor
@Observable
public final class TrackDetailModel: DetailPageModel {
    public let rows: RowActions
    public let resolution: HitResolution
    public let wrongAlbum: WrongAlbumModel
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let frame: DetailFrame

    init(frame: DetailFrame, wrongAlbum: WrongAlbumModel) {
        self.frame = frame
        rows = frame.rows
        resolution = frame.resolution
        self.wrongAlbum = wrongAlbum
        frame.serve(self)
    }

    public func load() async {
        async let favorites: Void = rows.loadFavorites()
        await resolution.loadIfNeeded()
        await favorites
        followAcquisitions()
    }

    @discardableResult
    public func refresh() async -> RequestFailure? {
        let failure = await resolution.load()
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
        frame.start(following: { nil })
    }
}
