import AltuneSearch
import AltuneShared
import Foundation

public enum ScreenFixtures {
    public static let query = "daft punk"
    public static let artistName = "Daft Punk"
    public static let albumTitle = "Discovery"
    public static let trackTitle = "Get Lucky"
    public static let unreleasedTitle = "Lost Tape"
    public static let recentQueries = ["daft punk", "discovery", "get lucky"]

    public enum LibraryScene: String, CaseIterable, Sendable {
        case short
        case paged
        case nextPageFails
    }

    public static func servers(library: LibraryScene = .short) -> ScreenServers {
        ScreenServers(library: library)
    }

    static let shortLibrary = [
        LibraryTrack(id: "u1", title: trackTitle) {
            $0.artist = artistName
            $0.album = "Random Access Memories"
            $0.durationSeconds = 248
            $0.status = .ready
        },
        LibraryTrack(id: "u2", title: "One More Time") {
            $0.artist = artistName
            $0.album = albumTitle
            $0.durationSeconds = 320
            $0.status = .pending
        },
    ]

    static let pagedLibrary = (1...150).map {
        LibraryTrack(id: TrackID("p\($0)"), title: "Song \($0)") {
            $0.artist = artistName
            $0.album = albumTitle
            $0.durationSeconds = 200
            $0.status = .ready
        }
    }

    static let artist = Hit(kind: .artist, title: artistName) {
        $0.identityKey = "id-artist"
        $0.favoriteKey = "fav-artist"
        $0.sources = [source("artist")]
        $0.ownedCount = 2
    }

    static let albums = [
        album("discovery", title: albumTitle, year: 2001, trackCount: 14, owned: 2),
        album("ram", title: "Random Access Memories", year: 2013, trackCount: 13, owned: nil),
    ]

    static let tracks = [
        track("lucky", title: trackTitle, owned: Ownership(trackID: "u1", status: .ready)),
        track("onemore", title: "One More Time", owned: Ownership(trackID: "u2", status: .pending)),
        track("digital", title: "Digital Love", owned: nil),
        track("harder", title: "Harder, Better, Faster, Stronger", owned: nil),
    ]

    static let unreleased = [
        UnreleasedHit(identityKey: "leak-1", title: unreleasedTitle) {
            $0.artistName = artistName
            $0.releaseDate = "2027-03-01"
            $0.quality = "Lossless"
            $0.versions = [
                UnreleasedVersion(title: "Lost Tape", label: "Original", quality: "Lossless"),
                UnreleasedVersion(title: "Lost Tape (snippet)", label: "Snippet", quality: "Low"),
                UnreleasedVersion(title: "Lost Tape (demo)", quality: "Medium"),
            ]
            $0.openURL = URL(string: "https://example.com/lost-tape")
            $0.openHost = "example.com"
            $0.offStreaming = true
        },
        UnreleasedHit(identityKey: "leak-2", title: "Studio Sketch") {
            $0.artistName = artistName
            $0.versions = [UnreleasedVersion(title: "Studio Sketch")]
        },
    ]

    static func source(_ id: String) -> HitSource {
        HitSource(provider: "deezer", externalID: ExternalID(id))
    }

    private static func album(
        _ id: String, title: String, year: Int, trackCount: Int, owned: Int?
    ) -> Hit {
        Hit(kind: .album, title: title) {
            $0.subtitle = artistName
            $0.identityKey = "id-\(id)"
            $0.favoriteKey = "fav-\(id)"
            $0.sources = [source(id)]
            $0.year = year
            $0.trackCount = trackCount
            $0.ownedCount = owned
        }
    }

    private static func track(_ id: String, title: String, owned: Ownership?) -> Hit {
        Hit(kind: .track, title: title) {
            $0.subtitle = artistName
            $0.identityKey = "id-\(id)"
            $0.favoriteKey = "fav-\(id)"
            $0.sources = [source(id)]
            $0.year = 2013
            $0.durationSeconds = 248
            $0.album = id == "lucky" ? "Random Access Memories" : albumTitle
            $0.featuredArtists = id == "lucky" ? ["Pharrell Williams", "Nile Rodgers"] : []
            $0.ownership = owned
            $0.resultSignature = "sig-\(id)"
        }
    }
}

public struct ScreenServers: Sendable {
    public let search = CannedSearchServer()
    let library: ScreenFixtures.LibraryScene

    package var all: SearchServers {
        SearchServers(
            catalog: CatalogServers(search: search, detail: CannedDetailServer(library: library)),
            collection: CollectionServers(
                favorites: CannedFavoritesServer(), library: CannedLibraryServer()))
    }
}

extension SearchFeature {
    public init(servers: ScreenServers, device: SearchDevice, reporting: SearchReporting) {
        self.init(servers: servers.all, device: device, reporting: reporting)
    }
}

public struct CannedSearchServer: SearchServer {
    package func search(_ request: SearchRequest) async throws(RequestFailure) -> SearchPage {
        let everything = ScreenFixtures.albums + ScreenFixtures.tracks + [ScreenFixtures.artist]
        let wanted =
            request.kinds.isEmpty
            ? everything : everything.filter { request.kinds.contains($0.kind) }
        let start = min(request.offset, wanted.count)
        let end = min(start + request.limit, wanted.count)
        let shown = Array(wanted[start..<end])
        return SearchPage(query: request.query.text) {
            $0.offset = start
            $0.hasMore = end < wanted.count
            $0.results = shown
            guard start == 0 else { return }
            $0.topResult = request.kinds.isEmpty ? ScreenFixtures.artist : shown.first
            $0.sections =
                request.kinds.isEmpty ? Self.sections : Self.blended(wanted, top: shown.first)
        }
    }

    private static func blended(_ wanted: [Hit], top: Hit?) -> [HitSection] {
        let rest = wanted.filter { $0.identityKey != top?.identityKey }
        let kinds = rest.map(\.kind).reduce(into: [HitKind]()) { kinds, kind in
            if !kinds.contains(kind) { kinds.append(kind) }
        }
        return kinds.map { kind in
            let items = rest.filter { $0.kind == kind }
            let shown = Array(items.prefix(sectionCap))
            return HitSection(kind: kind, hasMore: items.count > sectionCap, items: shown)
        }
    }

    private static let sectionCap = 10

    package func suggest(_ query: String) async throws(RequestFailure) -> [Suggestion] {
        [
            Suggestion(text: "daft punk", kind: .artist),
            Suggestion(text: "daft punk discovery", kind: .album),
            Suggestion(text: "daft punk get lucky", kind: .track),
        ]
    }

    package func history() async throws(RequestFailure) -> [HistoryEntry] {
        ScreenFixtures.recentQueries.map { HistoryEntry(query: $0) }
    }

    package func record(query: String, _ writing: Writing) async throws(RequestFailure) {}

    package func clearHistory(_ writing: Writing) async throws(RequestFailure) {}

    public func unreleased(matching query: String) async throws(RequestFailure) -> [UnreleasedHit] {
        ScreenFixtures.unreleased
    }

    private static let sections = [
        HitSection(kind: .album, hasMore: false, items: ScreenFixtures.albums),
        HitSection(kind: .track, hasMore: true, items: ScreenFixtures.tracks),
        HitSection(kind: .artist, hasMore: false, items: [ScreenFixtures.artist]),
    ]
}

struct CannedDetailServer: DetailServer {
    let library: ScreenFixtures.LibraryScene

    func albumTracks(
        of source: HitSource,
        hint: AlbumHint
    ) async throws(RequestFailure) -> HitList {
        HitList(items: ScreenFixtures.tracks)
    }

    func relatedTracks(of source: HitSource) async throws(RequestFailure) -> HitList {
        HitList(items: Array(ScreenFixtures.tracks.dropFirst()))
    }

    func artistContent(of source: HitSource) async throws(RequestFailure) -> ArtistContent {
        ArtistContent(
            topTracks: HitList(items: ScreenFixtures.tracks),
            albums: HitList(items: ScreenFixtures.albums))
    }

    func artistUnreleased(
        of source: HitSource,
        artistName: String,
        matching query: String
    ) async throws(RequestFailure) -> UnreleasedList {
        let kept = ScreenFixtures.unreleased.filter {
            query.isEmpty || $0.title.localizedCaseInsensitiveContains(query)
        }
        return UnreleasedList(items: kept)
    }

    func libraryTracks(
        _ filter: LibraryFilter,
        _ page: LibraryPageRequest
    ) async throws(RequestFailure) -> LibraryTrackPage {
        if library == .nextPageFails, page.offset > 0 { throw .offline }
        let items = library == .short ? ScreenFixtures.shortLibrary : ScreenFixtures.pagedLibrary
        let start = min(page.offset, items.count)
        let end = min(start + page.limit, items.count)
        return LibraryTrackPage(items: Array(items[start..<end]), total: items.count)
    }

    func releaseYear(of lookup: EnrichmentLookup) async throws(RequestFailure) -> Int? {
        lookup.title == ScreenFixtures.trackTitle ? 2013 : nil
    }

    func guestArtists(of lookup: EnrichmentLookup) async throws(RequestFailure) -> [String] {
        []
    }

    func reportWrongAlbum(
        _ report: WrongAlbumReport,
        _ writing: Writing
    ) async throws(RequestFailure) {}
}

struct CannedFavoritesServer: FavoritesServer {
    func list() async throws(RequestFailure) -> FavoriteList {
        FavoriteList(
            entries: [
                FavoriteEntry(
                    key: "fav-lucky",
                    ref: FavoriteRef(kind: .track, title: ScreenFixtures.trackTitle) {
                        $0.subtitle = ScreenFixtures.artistName
                    })
            ], total: 1)
    }

    func add(
        _ ref: FavoriteRef,
        _ writing: Writing
    ) async throws(RequestFailure) -> FavoriteAddOutcome {
        .added
    }

    func remove(_ ref: FavoriteRef, _ writing: Writing) async throws(RequestFailure) {}
}

struct CannedLibraryServer: LibraryServer {
    func addTrack(
        _ track: NewTrack,
        _ writing: Writing
    ) async throws(RequestFailure) -> SavedTrack {
        SavedTrack(id: "saved", status: .pending)
    }

    func retryDownload(
        trackID: TrackID,
        _ writing: Writing
    ) async throws(RequestFailure) -> RetryOutcome {
        .started
    }
}
