import AltuneShared
import Foundation
import Observation

/// The library tracks of one scope (all, one album or one artist) under a search and a sort.
@MainActor
@Observable
public final class TrackListModel {
    public let list: PagedList<LibraryEntry>

    @ObservationIgnored private let poll: AcquisitionPoll

    init(
        scope: TrackScope,
        query: String,
        sort: LibrarySort?,
        library: any LibraryContentServer,
        clock: any WallClock
    ) {
        list = PagedList { offset throws(RequestFailure) in
            let page = try await library.tracks(
                in: scope,
                PageRequest(query: query, sort: sort, offset: offset)
            )
            return Chunk(items: page.items, hasMore: page.hasMore && !page.items.isEmpty)
        }
        poll = AcquisitionPoll(clock: clock)
    }

    public func load() async {
        await list.load()
        startPolling()
    }

    public func loadMore() async {
        await list.loadMore()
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
