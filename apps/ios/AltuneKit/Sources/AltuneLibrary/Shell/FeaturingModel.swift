import AltuneShared
import Observation

/// The library tracks an artist is featured on. The server finds them from the artist's name or
/// ids; a link carrying neither cannot be asked about, so it never calls. A track that is still
/// downloading is looked at again every five seconds while the page is open.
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
        playback: PlaybackActions
    ) {
        self.artist = artist
        self.library = library
        self.playback = playback
        poll = AcquisitionPoll(clock: clock)
        actions = TrackActions(library: library)
        actions.onDeleted = { [weak self] id in self?.drop(id) }
        actions.onRetried = { [weak self] _ in await self?.refresh() }
    }

    /// True when the link has no name and no id, so there is nothing to look up.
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

    /// Reads it again, keeping what is shown if the read fails.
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

    /// The screen stops the looking when it goes away.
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
