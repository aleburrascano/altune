#if DEBUG
    import AltuneSearch
    import AltuneSearchTesting
    import AltuneShared

    enum FixtureSearch {
        @MainActor
        static func makeFeature() -> SearchFeature {
            SearchFeature(servers: ScreenFixtures.servers(), clock: SystemWallClock())
        }
    }
#endif
