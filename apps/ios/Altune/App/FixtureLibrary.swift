#if DEBUG
    import AltuneLibrary
    import AltuneLibraryTesting
    import AltuneShared
    import Foundation

    enum FixtureLibrary {
        @MainActor
        static func makeFeature(
            playback: any LibraryPlayback, downloads: any LibraryDownloads
        ) -> LibraryFeature {
            LibraryFeature(
                servers: LibraryScreenFixtures.servers(),
                downloads: downloads,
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
