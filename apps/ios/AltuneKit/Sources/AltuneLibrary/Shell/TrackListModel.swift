import AltuneShared
import Foundation
import Observation

/// The library tracks of one scope (all, one album or one artist) under a search and a sort, with
/// what a person does with them: delete or retry one, select many and delete, add to the queue,
/// play all and shuffle. A new list is a new set of all of these, so the selection never outlives
/// the rows it was made on.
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
        poll = AcquisitionPoll(clock: feature.clock)
        actions = feature.makeTrackActions()
        selection = feature.makeTrackSelection()
        playback = feature.makePlaybackActions()
        selection.onDeleted = { [list] ids in list.remove(ids: ids) }
        actions.onDeleted = { [list] id in list.remove(ids: [id]) }
        actions.onRetried = { [weak self] _ in await self?.refresh() }
    }

    /// The tracks chosen, in list order.
    public var selectedTracks: [LibraryEntry] {
        list.items.filter { selection.isSelected($0.id) }
    }

    /// True when every row shown is chosen (the pages not loaded yet do not count).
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

    /// Loads the first page unless it is in; a list back on screen looks again at what downloads.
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

    /// Reads the shown pages again, and looks again every five seconds if a track is now
    /// downloading (after a retry, a track that was failed is pending again).
    public func refresh() async {
        await list.refresh()
        startPolling()
    }

    /// Looks again every five seconds while a track is downloading. The screen stops it when it
    /// goes away.
    public func startPolling() {
        poll.start(
            while: { [list] in list.items.contains { $0.status == .pending } },
            refresh: { [list] in await list.refresh() }
        )
    }

    public func stopPolling() {
        poll.stop()
    }

    public func waitForPollingToEnd() async {
        await poll.finished()
    }
}
