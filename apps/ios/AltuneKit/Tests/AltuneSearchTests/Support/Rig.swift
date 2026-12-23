import AltuneAuthTesting
import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import Foundation
import Testing

struct Rig {
    static let start = Date(timeIntervalSince1970: 1_800_000_000)
    static let eventID: EventID = "event-1"

    let search = FakeSearchServer()
    let detail = FakeDetailServer()
    let favorites = FakeFavoritesServer()
    let library = FakeLibraryServer()
    let playback = RecordingPlayback()
    let clock = ManualWallClock(start: start)

    static func feature(
        servers: SearchServers,
        playback: any PlaybackPort = RecordingPlayback(),
        clock: any WallClock = ManualWallClock(start: start),
        signals: SearchSignals = .silent
    ) -> SearchFeature {
        SearchFeature(
            servers: servers,
            device: SearchDevice(playback: playback, clock: clock),
            reporting: SearchReporting(signals: signals, makeEventID: { eventID }))
    }

    static func target(_ hit: Hit) throws -> DetailTarget {
        try #require(DetailTarget(hit: hit))
    }

    var servers: SearchServers {
        SearchServers(
            catalog: CatalogServers(search: search, detail: detail),
            collection: CollectionServers(favorites: favorites, library: library))
    }

    var feature: SearchFeature {
        feature(signals: .silent)
    }

    func feature(signals: SearchSignals, clock: (any WallClock)? = nil) -> SearchFeature {
        Self.feature(
            servers: servers, playback: playback, clock: clock ?? self.clock, signals: signals)
    }

    @MainActor
    func searchModel() -> SearchModel {
        feature.makeSearchModel()
    }

    @MainActor
    func rowActions() -> RowActions {
        feature.makeSearchModel().rows
    }
}
