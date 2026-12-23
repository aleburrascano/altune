import AltuneAuthTesting
import AltuneSearch
import AltuneSearchTesting
import Foundation

struct Rig {
    static let start = Date(timeIntervalSince1970: 1_800_000_000)
    static let eventID: EventID = "event-1"

    let search = FakeSearchServer()
    let detail = FakeDetailServer()
    let favorites = FakeFavoritesServer()
    let library = FakeLibraryServer()
    let playback = RecordingPlayback()
    let clock = ManualWallClock(start: start)

    var feature: SearchFeature {
        feature(signals: .silent)
    }

    func feature(signals: SearchSignals) -> SearchFeature {
        SearchFeature(
            servers: SearchServers(
                catalog: CatalogServers(search: search, detail: detail),
                collection: CollectionServers(favorites: favorites, library: library)),
            device: SearchDevice(playback: playback, clock: clock),
            reporting: SearchReporting(signals: signals, makeEventID: { Self.eventID }))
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
