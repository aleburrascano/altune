#if DEBUG
    import AltuneSearch
    import AltuneSearchTesting
    import AltuneShared
    import Foundation

    enum FixtureSearch {
        @MainActor
        static func makeFeature(playback: any PlaybackPort) -> SearchFeature {
            SearchFeature(
                servers: ScreenFixtures.servers(), playback: playback, clock: SystemWallClock(),
                signals: .silent, makeEventID: { UUID().uuidString })
        }
    }
#endif
