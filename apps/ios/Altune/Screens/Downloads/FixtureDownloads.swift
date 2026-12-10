#if DEBUG
    import AltuneDownload
    import AltuneDownloadTesting

    enum FixtureDownloads {
        static let sceneVariable = "ALTUNE_UI_DOWNLOADS"

        @MainActor
        static func makeService(
            environment: [String: String],
            invalidator: LibraryInvalidator
        ) -> DownloadsService {
            let name = environment[sceneVariable] ?? DownloadFixtures.Scene.idle.rawValue
            guard let scene = DownloadFixtures.Scene(rawValue: name) else {
                fatalError("\(sceneVariable) is \(name); it must be one of \(scenes)")
            }
            return DownloadFixtures.service(
                scene: scene, onLibraryChanged: { invalidator.invalidate() })
        }

        private static var scenes: String {
            DownloadFixtures.Scene.allCases.map(\.rawValue).joined(separator: ", ")
        }
    }
#endif
