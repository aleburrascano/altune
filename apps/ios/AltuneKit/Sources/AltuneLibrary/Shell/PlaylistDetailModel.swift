import AltuneShared
import AltuneStrings
import Observation

@MainActor
@Observable
public final class PlaylistDetailModel {
    public static let notLoaded = Strings.Library.Playlist.NotLoaded.failed

    public private(set) var state: Load<PlaylistDetail> = .loading
    public let actions: TrackActions
    public let playback: PlaybackActions

    @ObservationIgnored private let id: String
    @ObservationIgnored private let server: any PlaylistsServer
    @ObservationIgnored private let playlists: PlaylistsModel
    @ObservationIgnored private let poll: AcquisitionPoll

    init(
        id: String,
        server: any PlaylistsServer,
        playlists: PlaylistsModel,
        clock: any WallClock,
        actions: TrackActions,
        playback: PlaybackActions
    ) {
        self.id = id
        self.server = server
        self.playlists = playlists
        self.actions = actions
        self.playback = playback
        poll = AcquisitionPoll(clock: clock)
        actions.onRetried = { [weak self] _ in await self?.refresh() }
    }

    public var playlist: Playlist? {
        state.value?.playlist
    }

    public var tracks: [LibraryEntry] {
        state.value?.tracks ?? []
    }

    public var isBusy: Bool {
        playlists.isBusy
    }

    public func load() async {
        state = .loading
        do throws(RequestFailure) {
            state = .loaded(try await server.detail(id: id))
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
        if let detail = try? await server.detail(id: id) {
            state = .loaded(detail)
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

    public func rename(to name: String) async -> PlaylistOutcome<Playlist> {
        guard let playlist else { return .rejected(Self.notLoaded) }
        return await refreshing(await playlists.rename(playlist, to: name))
    }

    public func delete() async -> PlaylistOutcome<Void> {
        guard let playlist else { return .rejected(Self.notLoaded) }
        return await playlists.delete(playlist)
    }

    public func remove(_ track: LibraryEntry) async -> PlaylistOutcome<String> {
        guard let playlist else { return .rejected(Self.notLoaded) }
        let name = playlist.name
        let outcome = await refreshing(await playlists.removeTracks([track.id], from: playlist))
        return outcome.map { LibraryDisplay.removed($0, from: name) }
    }

    public func canMove(_ track: LibraryEntry, by step: Int) -> Bool {
        guard let index = tracks.firstIndex(where: { $0.id == track.id }) else { return false }
        return tracks.indices.contains(index + step)
    }

    public func move(_ track: LibraryEntry, by step: Int) async -> PlaylistOutcome<Void> {
        guard let playlist else { return .rejected(Self.notLoaded) }
        guard canMove(track, by: step),
            let index = tracks.firstIndex(where: { $0.id == track.id })
        else { return .done(()) }
        var ids = tracks.map(\.id)
        ids.swapAt(index, index + step)
        return await refreshing(await playlists.reorder(ids, in: playlist))
    }

    public func add(_ trackIDs: [String]) async -> PlaylistOutcome<AddOutcome> {
        guard let playlist else { return .rejected(Self.notLoaded) }
        return await refreshing(await playlists.addTracks(trackIDs, to: playlist))
    }

    public func playAll() {
        playback.playAll(tracks)
    }

    public func shuffle() {
        playback.shuffle(tracks)
    }

    private func refreshing<Value: Sendable>(
        _ outcome: PlaylistOutcome<Value>
    ) async -> PlaylistOutcome<Value> {
        if case .done = outcome { await refresh() }
        return outcome
    }
}
