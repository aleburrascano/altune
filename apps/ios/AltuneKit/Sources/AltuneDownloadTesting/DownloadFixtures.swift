import AltuneDownload
import Foundation

public enum DownloadFixtures {
    public enum Scene: String, CaseIterable, Sendable {
        case idle
        case finding
        case downloading
        case finishing
        case done
        case failed
        case threeFailed
        case mixed
        case retryWaits
        case retryRefused
        case trackGone
        case replaceFailed
        case interrupted
        case more
    }

    @MainActor
    public static func service(
        scene: Scene,
        onLibraryChanged: @escaping @MainActor @Sendable () -> Void = {}
    ) -> DownloadsService {
        service(
            scene: scene, acquisition: ScriptedAcquisition(outcome: .refused(.coolingDown)),
            onLibraryChanged: onLibraryChanged)
    }

    @MainActor
    package static func service(
        scene: Scene,
        acquisition: any AcquisitionPort,
        onLibraryChanged: @escaping @MainActor @Sendable () -> Void = {}
    ) -> DownloadsService {
        let service = DownloadsService(
            DownloadsService.Dependencies(
                stream: EventStream.Dependencies(
                    opener: SilentStreamOpener(),
                    timers: FrozenTimers(),
                    random: { 0 },
                    now: { Date(timeIntervalSince1970: 0) }
                ),
                acquisition: acquisition,
                hooks: DownloadHooks(
                    onLibraryChanged: onLibraryChanged, onAudioReplaced: { _ in },
                    reporting: .silent),
                warn: { _ in }))
        for event in events(for: scene) { service.store.send(event) }
        service.store.setCutOff(scene == .interrupted)
        service.store.setPart(scene == .more)
        return service
    }

    private static let city = TrackID("city")
    private static let lucky = TrackID("lucky")
    private static let lights = TrackID("lights")

    private static let cityStarted = LifecycleEvent.news(
        city, .started(TrackNames(title: "Midnight City", artist: "M83")))
    private static let luckyStarted = LifecycleEvent.news(
        lucky, .started(TrackNames(title: "Get Lucky", artist: "Daft Punk")))
    private static let lightsStarted = LifecycleEvent.news(
        lights, .started(TrackNames(title: "Blinding Lights", artist: "The Weeknd")))

    private static let mixed: [LifecycleEvent] = [
        cityStarted, .news(city, .progressed(.downloading, .unknown)), luckyStarted,
        lightsStarted, .news(lights, .failed(.noMatchFound)),
    ]

    private static let retries: [Scene: [LifecycleEvent]] = [
        .retryWaits: [.retry(lights, .sent)],
        .retryRefused: [.retry(lights, .sent), .retry(lights, .refused(.coolingDown))],
        .trackGone: [.retry(lights, .sent), .retry(lights, .refused(.notFound))],
    ]

    private static func events(for scene: Scene) -> [LifecycleEvent] {
        switch scene {
        case .idle:
            []
        case .finding:
            [cityStarted]
        case .downloading, .interrupted:
            [cityStarted, .news(city, .progressed(.downloading, .unknown))]
        case .finishing:
            [cityStarted, .news(city, .progressed(.finishing, .unknown))]
        case .done:
            [cityStarted, .news(city, .completed), .timeUp(city)]
        case .failed:
            [cityStarted, .news(city, .failed(.noMatchFound))]
        case .threeFailed:
            [
                cityStarted, .news(city, .failed(.noMatchFound)),
                luckyStarted, .news(lucky, .failed(.sourceUnavailable)),
                .news(TrackID("untitled"), .failed(.unknown)),
            ]
        case .replaceFailed:
            [cityStarted, .news(city, .replaceFailed)]
        case .mixed, .more, .retryWaits, .retryRefused, .trackGone:
            mixed + retries[scene, default: []]
        }
    }
}
