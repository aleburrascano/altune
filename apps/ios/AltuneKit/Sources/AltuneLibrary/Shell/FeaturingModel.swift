import AltuneShared
import Observation

@MainActor
@Observable
public final class FeaturingModel {
    public let artist: FeaturedArtist
    public private(set) var state: Load<FeaturingList> = .loading
    public let actions: TrackActions
    public let playback: PlaybackActions

    @ObservationIgnored private let library: any LibraryContentServer
    @ObservationIgnored private let poll: AcquisitionPoll

    init(
        artist: FeaturedArtist,
        library: any LibraryContentServer,
        clock: any WallClock,
        actions: TrackActions,
        playback: PlaybackActions
    ) {
        self.artist = artist
        self.library = library
        self.actions = actions
        self.playback = playback
        poll = AcquisitionPoll(clock: clock)
        actions.onDeleted = { [weak self] id in self?.drop(id) }
        actions.onRetried = { [weak self] _ in await self?.refresh() }
    }

    public var linkIsIncomplete: Bool {
        !artist.isIdentified
    }

    public var tracks: [LibraryEntry] {
        state.value?.items ?? []
    }

    public func load() async {
        guard !linkIsIncomplete else { return }
        state = .loading
        do throws(RequestFailure) {
            state = .loaded(try await library.featuring(artist))
        } catch {
            state = error == .cancelled ? .loading : .failed(error)
        }
        startPolling()
    }

    public func loadIfNeeded() async {
        guard state.value == nil else { return startPolling() }
        await load()
    }

    public func refresh() async {
        guard state.value != nil else { return await load() }
        if let list = try? await library.featuring(artist) {
            state = .loaded(list)
        }
        startPolling()
    }

    public func startPolling() {
        poll.start(
            while: { [weak self] in self?.tracks.contains { $0.status == .pending } ?? false },
            refresh: { [weak self] in await self?.refresh() }
        )
    }

    public func disappear() {
        stopPolling()
        actions.forgetRefusals()
    }

    public func stopPolling() {
        poll.stop()
    }

    public func waitForPollingToEnd() async {
        await poll.finished()
    }

    private func drop(_ id: String) {
        guard let list = state.value else { return }
        let kept = list.items.filter { $0.id != id }
        state = .loaded(FeaturingList(items: kept, total: max(list.total - 1, kept.count)))
    }
}
