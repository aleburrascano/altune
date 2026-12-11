#if DEBUG
    import AltuneOffline
    import AltuneOfflineTesting
    import AltuneShared
    import Foundation

    enum FixtureOffline {
        static let sceneVariable = "ALTUNE_UI_OFFLINE"
        static let userID = "fixture-user"
        static let mixedStatuses: [String: PinStatus] = [
            "t1": .ready, "t4": .downloading, "t5": .failed,
        ]
        static let savedStatuses: [String: PinStatus] = [
            "t1": .ready, "t4": .ready, "t5": .ready,
        ]

        private static let songBytes = 5 * 1_024 * 1_024
        private static let readyTracks = ["t1", "t4", "t5"]

        enum Scene: String, CaseIterable {
            case off
            case empty
            case mixed
            case saved
            case full
        }

        @MainActor
        static func makeControls(environment: [String: String]) -> OfflineControls? {
            let name = environment[sceneVariable] ?? Scene.empty.rawValue
            guard let scene = Scene(rawValue: name) else {
                fatalError(
                    "\(sceneVariable) is \(name); it must be one of \(Scene.allCases.map(\.rawValue))"
                )
            }
            guard scene != .off else { return nil }
            let downloader = FakeAudioDownloader()
            script(downloader, scene: scene)
            let service = OfflineService(
                store: InMemoryFileStore(),
                urls: FakePinnedAudioURLs(),
                downloader: downloader,
                clock: SystemWallClock(),
                random: { 0 },
                limits: scene == .full ? OfflineLimits(maxPinnedBytes: 0) : .standard
            )
            Task { @MainActor in
                await service.signIn(userID: userID)
                if scene == .mixed || scene == .saved { service.pinMany(readyTracks) }
            }
            return OfflineControls(service: service)
        }

        private static func script(_ downloader: FakeAudioDownloader, scene: Scene) {
            let song = Data(repeating: 0, count: songBytes)
            for id in readyTracks {
                downloader.script(FakePinnedAudioURLs.url(for: id), [.succeed(song)])
            }
            if scene == .mixed {
                downloader.script(FakePinnedAudioURLs.url(for: "t4"), [.hold])
                downloader.script(FakePinnedAudioURLs.url(for: "t5"), [.fail(.status(404))])
            }
        }
    }
#endif
