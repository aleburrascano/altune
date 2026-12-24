import AltuneShared
import Foundation
import Observation

@MainActor
@Observable
public final class TrackListModel {
    public let list: PagedList<LibraryEntry>
    public let actions: TrackActions
    public let selection: TrackSelection
    public let playback: PlaybackActions

    @ObservationIgnored private let poll: AcquisitionPoll

    init(
        feature: LibraryFeature,
        scope: TrackScope,
        query: String,
        sort: LibrarySort?
    ) {
        let library = feature.servers.library
        list = PagedList { offset throws(RequestFailure) in
            let page = try await library.tracks(
                in: scope,
                PageRequest(query: query, sort: sort, offset: offset)
            )
            return Chunk(items: page.items, hasMore: page.hasMore && !page.items.isEmpty)
        }
        list.onNextPage = feature.signals.listEndNear
        poll = AcquisitionPoll(clock: feature.clock)
        actions = feature.makeTrackActions()
        selection = feature.makeTrackSelection()
        playback = feature.makePlaybackActions()
        selection.onDeleted = { [list] ids in list.remove(ids: ids) }
        actions.onDeleted = { [list] id in list.remove(ids: [id]) }
        actions.onRetried = { [weak self] _ in await self?.refresh() }
    }

    public var selectedTracks: [LibraryEntry] {
        list.items.filter { selection.isSelected($0.id) }
    }

    public var isEverythingSelected: Bool {
        let shown = Set(list.items.map(\.id))
        return !shown.isEmpty && selection.selected.isSuperset(of: shown)
    }

    public func toggleSelectAll() {
        selection.toggleAll(of: list.items.map(\.id))
    }

    public func addSelectedToQueue() {
        playback.addToQueue(selectedTracks)
        selection.clear()
    }

    public func playAll() async {
        await playback.playAll(of: list)
    }

    public func shuffle() async {
        await playback.shuffle(of: list)
    }

    public func load() async {
        await list.load()
        startPolling()
    }

    public func loadIfNeeded() async {
        if list.state.value == nil {
            await load()
        } else {
            startPolling()
        }
    }

    public func loadMore() async {
        await list.loadMore()
        startPolling()
    }

    public func refresh() async {
        await list.refresh()
        startPolling()
    }

    public func startPolling() {
        poll.start(
            while: { [list] in list.items.contains { $0.status == .pending } },
            refresh: { [list] in await list.refresh() }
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
}
