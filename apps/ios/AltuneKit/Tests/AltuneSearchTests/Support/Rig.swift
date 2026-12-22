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
                search: search,
                detail: detail,
                favorites: favorites,
                library: library
            ),
            playback: playback,
            clock: clock,
            signals: signals,
            makeEventID: { Self.eventID }
        )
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
