#if DEBUG
    import AltuneSearch
    import AltuneSearchTesting
    import AltuneShared

    enum FixtureSearch {
        static let libraryVariable = "ALTUNE_UI_SEARCH_LIBRARY"

        @MainActor
        static func makeFeature(
            playback: any PlaybackPort,
            downloads: any DownloadsPort,
            environment: [String: String]
        ) -> SearchFeature {
            let name = environment[libraryVariable] ?? ScreenFixtures.LibraryScene.short.rawValue
            guard let library = ScreenFixtures.LibraryScene(rawValue: name) else {
                fatalError("\(libraryVariable) is \(name); it must be one of \(libraryScenes)")
            }
            return SearchFeature(
                servers: ScreenFixtures.servers(library: library),
                device: SearchDevice(
                    playback: playback, downloads: downloads, clock: SystemWallClock()),
                reporting: SearchReporting())
        }

        private static var libraryScenes: String {
            ScreenFixtures.LibraryScene.allCases.map(\.rawValue).joined(separator: ", ")
        }
    }
#endif
