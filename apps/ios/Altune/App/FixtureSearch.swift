#if DEBUG
    import AltuneSearch
    import AltuneSearchTesting
    import AltuneShared

    enum FixtureSearch {
        @MainActor
        static func makeFeature(playback: any PlaybackPort = PlayerComingSoon()) -> SearchFeature {
            SearchFeature(
                servers: ScreenFixtures.servers(), playback: playback, clock: SystemWallClock())
        }
    }
#endif
