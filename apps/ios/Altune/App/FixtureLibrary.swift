#if DEBUG
    import AltuneLibrary
    import AltuneLibraryTesting
    import AltuneShared
    import Foundation

    enum FixtureLibrary {
        @MainActor
        static func makeFeature() -> LibraryFeature {
            LibraryFeature(
                servers: LibraryScreenFixtures.servers(),
                clock: SystemWallClock(),
                newKey: { UUID().uuidString }
            )
        }

        @MainActor
        static func makeAppearance() -> AppearanceModel {
            AppearanceModel(store: MemoryAppearanceStore())
        }
    }
#endif
