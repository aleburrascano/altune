import AltuneLibrary
import AltuneShared
import Foundation

public enum LibraryScreenFixtures {
    public static let playlistName = "Road Trip"
    public static let featuredName = "Pharrell Williams"
    public static let artistName = "Daft Punk"
    public static let albumTitle = "Discovery"
    public static let readyTitle = "Get Lucky"
    public static let downloadingTitle = "One More Time"
    public static let failedTitle = "Digital Love"

    public static func servers() -> LibraryServers {
        LibraryServers(
            library: CannedLibraryContentServer(),
            playlists: CannedPlaylistsServer(),
            maintenance: CannedMaintenanceServer()
        )
    }

    public static let tracks = [
        LibraryEntry(
            id: "t1", title: readyTitle, artist: artistName, album: "Random Access Memories",
            durationSeconds: 248, status: .ready),
        LibraryEntry(
            id: "t2", title: downloadingTitle, artist: artistName, album: albumTitle,
            durationSeconds: 320, status: .pending),
        LibraryEntry(
            id: "t3", title: failedTitle, artist: artistName, album: albumTitle,
            durationSeconds: 301, status: .failed),
        LibraryEntry(
            id: "t4", title: "Harder, Better, Faster, Stronger", artist: artistName,
            album: albumTitle, durationSeconds: 224, status: .ready),
        LibraryEntry(
            id: "t5", title: "Instant Crush", artist: artistName,
            album: "Random Access Memories", durationSeconds: 337, status: .ready),
    ]

    static let albums = [
        AlbumGroup(
            key: "a1", identityKey: "i1", album: albumTitle, artist: artistName, year: 2001,
            trackCount: 3),
        AlbumGroup(
            key: "a2", identityKey: "i2", album: "Random Access Memories", artist: artistName,
            year: 2013, trackCount: 2),
        AlbumGroup(
            key: "a3", identityKey: "i3", album: "Homework", artist: artistName, year: 1997,
            trackCount: 1),
    ]

    static let artists = [
        ArtistGroup(key: "r1", identityKey: "j1", artist: artistName, trackCount: 5),
        ArtistGroup(key: "r2", identityKey: "j2", artist: featuredName, trackCount: 1),
        ArtistGroup(key: "r3", identityKey: "j3", artist: "Nile Rodgers", trackCount: 1),
    ]

    static let playlists = [
        Playlist(id: "p1", name: playlistName, trackCount: 3),
        Playlist(id: "p2", name: "Late Night", trackCount: 2),
        Playlist(id: "p3", name: "Gym", trackCount: 0),
    ]
}

struct CannedLibraryContentServer: LibraryContentServer {
    func tracks(
        in scope: TrackScope,
        _ request: PageRequest
    ) async throws(RequestFailure) -> TrackPage {
        let rows = LibraryScreenFixtures.tracks
        let kept: [LibraryEntry]
        switch scope {
        case .all: kept = rows
        case .album(let key): kept = rows.filter { Self.albumKey(of: $0) == key }
        case .artist: kept = rows
        }
        let items = Array(kept.dropFirst(request.offset).prefix(request.limit))
        return TrackPage(
            items: items, total: kept.count, offset: request.offset,
            hasMore: request.offset + items.count < kept.count)
    }

    private static func albumKey(of track: LibraryEntry) -> String {
        LibraryScreenFixtures.albums.first { $0.album == track.album }?.identityKey ?? ""
    }

    func albums(_ request: PageRequest) async throws(RequestFailure) -> GroupPage<AlbumGroup> {
        GroupPage(items: LibraryScreenFixtures.albums, total: LibraryScreenFixtures.albums.count)
    }

    func artists(_ request: PageRequest) async throws(RequestFailure) -> GroupPage<ArtistGroup> {
        GroupPage(items: LibraryScreenFixtures.artists, total: LibraryScreenFixtures.artists.count)
    }

    func featuring(_ artist: FeaturedArtist) async throws(RequestFailure) -> FeaturingList {
        let items = Array(LibraryScreenFixtures.tracks.prefix(1))
        return FeaturingList(items: items, total: items.count)
    }

    func facts(trackID: String) async throws(RequestFailure) -> TrackFacts? { nil }

    func deleteTrack(id: String) async throws(RequestFailure) {}

    func retryDownload(trackID: String) async throws(RequestFailure) {}

    func reacquire(trackID: String) async throws(RequestFailure) {}

    func setTrackNumber(id: String, to number: Int) async throws(RequestFailure) {}
}

struct CannedPlaylistsServer: PlaylistsServer {
    func list(_ request: PlaylistListRequest) async throws(RequestFailure) -> GroupPage<Playlist> {
        GroupPage(
            items: LibraryScreenFixtures.playlists, total: LibraryScreenFixtures.playlists.count)
    }

    func detail(id: String) async throws(RequestFailure) -> PlaylistDetail {
        guard let playlist = LibraryScreenFixtures.playlists.first(where: { $0.id == id }) else {
            throw .refused(.notFound)
        }
        let tracks = Array(LibraryScreenFixtures.tracks.prefix(playlist.trackCount))
        return PlaylistDetail(
            playlist: playlist,
            totalDurationSeconds: tracks.compactMap(\.durationSeconds).reduce(0, +),
            tracks: tracks)
    }

    func create(name: String, idempotencyKey: String) async throws(RequestFailure) -> Playlist {
        Playlist(id: "p-new", name: name, trackCount: 0)
    }

    func rename(id: String, to name: String) async throws(RequestFailure) -> Playlist {
        Playlist(id: id, name: name, trackCount: 0)
    }

    func delete(id: String) async throws(RequestFailure) {}

    func addTracks(
        _ trackIDs: [String],
        to playlistID: String
    ) async throws(RequestFailure) -> AddOutcome {
        AddOutcome(added: trackIDs.count, skipped: 0)
    }

    func removeTracks(
        _ trackIDs: [String],
        from playlistID: String
    ) async throws(RequestFailure) -> Int {
        trackIDs.count
    }

    func reorder(_ trackIDs: [String], in playlistID: String) async throws(RequestFailure) {}
}

struct CannedMaintenanceServer: MaintenanceServer {
    func backfillFeatured(offset: Int) async throws(RequestFailure) -> BackfillPage {
        BackfillPage(scanned: 5, updated: 2, truncated: false, nextOffset: 0)
    }

    func clearSearchHistory() async throws(RequestFailure) {}
}
