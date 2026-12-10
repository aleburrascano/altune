#if DEBUG
    import AltuneLibrary
    import AltuneLibraryTesting
    import AltuneShared
    import Foundation

    enum FixtureLibrary {
        @MainActor
        static func makeFeature(playback: any LibraryPlayback) -> LibraryFeature {
            LibraryFeature(
                servers: LibraryScreenFixtures.servers(),
                clock: SystemWallClock(),
                newKey: { UUID().uuidString },
                playback: playback
            )
        }

        @MainActor
        static func makeAppearance() -> AppearanceModel {
            AppearanceModel(store: MemoryAppearanceStore())
        }
    }
#endif
