import AltuneAuthTesting
import AltuneLibrary
import AltuneLibraryTesting
import Foundation

struct Rig {
    static let start = Date(timeIntervalSince1970: 1_800_000_000)

    let library = FakeLibraryContentServer()
    let playlists = FakePlaylistsServer()
    let maintenance = FakeMaintenanceServer()
    let downloads = FakeLibraryDownloads()
    let clock = ManualWallClock(start: start)

    var feature: LibraryFeature {
        makeFeature(newKey: { UUID().uuidString })
    }

    func makeFeature(newKey: @escaping @Sendable () -> String) -> LibraryFeature {
        LibraryFeature(
            servers: LibraryServers(
                library: library, playlists: playlists, maintenance: maintenance),
            downloads: downloads,
            clock: clock,
            newKey: newKey
        )
    }
}

enum Fixture {
    static func track(_ id: String, status: AcquisitionStatus = .ready) -> LibraryEntry {
        LibraryEntry(id: id, title: "Song \(id)", artist: "Artist", status: status)
    }

    static func tracks(
        _ ids: ClosedRange<Int>,
        status: AcquisitionStatus = .ready
    ) -> [LibraryEntry] {
        ids.map { track("t\($0)", status: status) }
    }

    static func page(
        _ items: [LibraryEntry],
        offset: Int = 0,
        total: Int? = nil,
        hasMore: Bool = false
    ) -> TrackPage {
        TrackPage(items: items, total: total ?? items.count, offset: offset, hasMore: hasMore)
    }

    static func album(_ id: String) -> AlbumGroup {
        AlbumGroup(
            key: "k\(id)", identityKey: "i\(id)", album: "Album \(id)", artist: "A", trackCount: 3)
    }

    static func playlist(_ id: String, name: String = "Mix") -> Playlist {
        Playlist(id: id, name: name, trackCount: 2)
    }
}
