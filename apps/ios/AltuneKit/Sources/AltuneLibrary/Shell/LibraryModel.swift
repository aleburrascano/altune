import AltuneShared
import Observation

/// The Library screen: which tab, which sort, what was typed, and the one list that shows.
/// Only the active tab has a list; changing the tab, the sort or the search makes a new one.
@MainActor
@Observable
public final class LibraryModel {
    public static let defaultChip = LibraryChip.playlists

    public private(set) var chip = LibraryModel.defaultChip
    public private(set) var sort = LibraryModel.defaultChip.defaultSort
    public private(set) var queryText = ""

    public private(set) var tracks: TrackListModel?
    public private(set) var albums: PagedList<AlbumGroup>?
    public private(set) var artists: PagedList<ArtistGroup>?

    public let playlistsModel: PlaylistsModel
    public let selection: TrackSelection
    public let actions: TrackActions

    @ObservationIgnored private let feature: LibraryFeature

    init(feature: LibraryFeature) {
        self.feature = feature
        playlistsModel = feature.makePlaylistsModel()
        selection = feature.makeTrackSelection()
        actions = feature.makeTrackActions()
        selection.onDeleted = { [weak self] ids in self?.tracks?.list.remove(ids: ids) }
        actions.onDeleted = { [weak self] id in self?.tracks?.list.remove(ids: [id]) }
        actions.onRetried = { [weak self] _ in await self?.tracks?.list.refresh() }
        rebuild()
    }

    /// What the server is asked for: empty until the text is long enough to search on.
    public var query: String {
        LibraryText.searchable(queryText)
    }

    /// The playlists list, while the Playlists tab shows.
    public var playlists: PagedList<Playlist>? {
        chip == .playlists ? playlistsModel.list : nil
    }

    public var sortOptions: [LibrarySort] {
        chip.sortOptions
    }

    /// Playlists are listed by sort only; the server has no text search for them.
    public var isSearchable: Bool {
        chip != .playlists
    }

    public func select(_ chip: LibraryChip) {
        guard chip != self.chip else { return }
        self.chip = chip
        sort = chip.defaultSort
        rebuild()
    }

    public func setSort(_ sort: LibrarySort) {
        guard sort != self.sort, chip.sortOptions.contains(sort) else { return }
        self.sort = sort
        rebuild()
    }

    public func setQuery(_ text: String) {
        let before = query
        queryText = text
        if query != before { rebuild() }
    }

    /// Loads the list that shows, unless it already has its first page.
    public func loadIfNeeded() async {
        switch chip {
        case .tracks:
            guard tracks?.list.state.value == nil else { return }
            await tracks?.load()
        case .albums:
            await albums?.loadIfNeeded()
        case .artists:
            await artists?.loadIfNeeded()
        case .playlists:
            await playlistsModel.list.loadIfNeeded()
        }
    }

    public func stopPolling() {
        tracks?.stopPolling()
    }

    private func rebuild() {
        tracks?.stopPolling()
        selection.clear()
        tracks = nil
        albums = nil
        artists = nil
        let servers = feature.servers
        let query = query
        let sort = sort
        switch chip {
        case .tracks:
            tracks = TrackListModel(
                scope: .all, query: query, sort: sort,
                library: servers.library, clock: feature.clock)
        case .albums:
            albums = PagedList { offset throws(RequestFailure) in
                let page = try await servers.library.albums(
                    PageRequest(query: query, sort: sort, offset: offset))
                return Chunk(
                    items: page.items,
                    hasMore: !page.items.isEmpty && offset + page.items.count < page.total)
            }
        case .artists:
            artists = PagedList { offset throws(RequestFailure) in
                let page = try await servers.library.artists(
                    PageRequest(query: query, sort: sort, offset: offset))
                return Chunk(
                    items: page.items,
                    hasMore: !page.items.isEmpty && offset + page.items.count < page.total)
            }
        case .playlists:
            playlistsModel.setSort(sort)
        }
    }
}
