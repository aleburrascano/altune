import AltuneShared
import Observation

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

    @ObservationIgnored private let feature: LibraryFeature

    init(feature: LibraryFeature) {
        self.feature = feature
        playlistsModel = feature.makePlaylistsModel()
        rebuild()
    }

    public var query: String {
        LibraryText.searchable(queryText)
    }

    public var playlists: PagedList<Playlist>? {
        chip == .playlists ? playlistsModel.list : nil
    }

    public var sortOptions: [LibrarySort] {
        chip.sortOptions
    }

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

    public var hasLoadedFirstPage: Bool {
        switch chip {
        case .tracks: tracks?.list.state.value != nil
        case .albums: albums?.state.value != nil
        case .artists: artists?.state.value != nil
        case .playlists: playlistsModel.list.state.value != nil
        }
    }

    public func loadIfNeeded() async {
        switch chip {
        case .tracks:
            await tracks?.loadIfNeeded()
        case .albums:
            await albums?.loadIfNeeded()
        case .artists:
            await artists?.loadIfNeeded()
        case .playlists:
            await playlistsModel.list.loadIfNeeded()
        }
    }

    public func refresh() async {
        switch chip {
        case .tracks:
            await tracks?.refresh()
        case .albums:
            await albums?.refresh()
        case .artists:
            await artists?.refresh()
        case .playlists:
            await playlistsModel.list.refresh()
        }
    }

    public func disappear() {
        tracks?.disappear()
    }

    public func stopPolling() {
        tracks?.stopPolling()
    }

    private func rebuild() {
        tracks?.stopPolling()
        tracks = nil
        albums = nil
        artists = nil
        let servers = feature.servers
        let query = query
        let sort = sort
        switch chip {
        case .tracks:
            tracks = TrackListModel(feature: feature, scope: .all, query: query, sort: sort)
        case .albums:
            albums = PagedList { offset throws(RequestFailure) in
                let page = try await servers.library.albums(
                    PageRequest(query: query, sort: sort, offset: offset))
                return Chunk(
                    items: page.items,
                    hasMore: !page.items.isEmpty && offset + page.items.count < page.total)
            }
            albums?.onNextPage = feature.signals.listEndNear
        case .artists:
            artists = PagedList { offset throws(RequestFailure) in
                let page = try await servers.library.artists(
                    PageRequest(query: query, sort: sort, offset: offset))
                return Chunk(
                    items: page.items,
                    hasMore: !page.items.isEmpty && offset + page.items.count < page.total)
            }
            artists?.onNextPage = feature.signals.listEndNear
        case .playlists:
            playlistsModel.setSort(sort)
        }
    }
}
