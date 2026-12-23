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
    }

    @MainActor
    public static func service(
        scene: Scene,
        retry: RetryOutcome = .refused(.coolingDown),
        onLibraryChanged: @escaping @MainActor @Sendable () -> Void = {}
    ) -> DownloadsService {
        let service = DownloadsService(
            DownloadsService.Dependencies(
                stream: EventStream.Dependencies(
                    opener: SilentStreamOpener(),
                    scheduler: FrozenScheduler(),
                    random: { 0 },
                    now: { Date(timeIntervalSince1970: 0) }
                ),
                acquisition: ScriptedAcquisition(outcome: retry),
                onLibraryChanged: onLibraryChanged,
                onAudioReplaced: { _ in }
            )
        )
        for event in events(for: scene) { service.store.send(event) }
        return service
    }

    static func events(for scene: Scene) -> [LifecycleEvent] {
        let city = Meta(title: "Midnight City", artist: "M83")
        switch scene {
        case .idle:
            return []
        case .finding:
            return [.started(trackID: "city", meta: city)]
        case .downloading:
            return [
                .started(trackID: "city", meta: city),
                .progressed(trackID: "city", phase: .downloading, meta: .none),
            ]
        case .finishing:
            return [
                .started(trackID: "city", meta: city),
                .progressed(trackID: "city", phase: .finishing, meta: .none),
            ]
        case .done:
            return [
                .started(trackID: "city", meta: city),
                .completed(trackID: "city"),
                .timer(trackID: "city", kind: .dwell),
            ]
        case .failed:
            return [.started(trackID: "city", meta: city), .failed(trackID: "city")]
        case .threeFailed:
            return [
                .started(trackID: "city", meta: city),
                .failed(trackID: "city"),
                .started(trackID: "lucky", meta: Meta(title: "Get Lucky", artist: "Daft Punk")),
                .failed(trackID: "lucky"),
                .failed(trackID: "untitled"),
            ]
        case .mixed:
            return [
                .started(trackID: "city", meta: city),
                .progressed(trackID: "city", phase: .downloading, meta: .none),
                .started(trackID: "lucky", meta: Meta(title: "Get Lucky", artist: "Daft Punk")),
                .started(
                    trackID: "lights", meta: Meta(title: "Blinding Lights", artist: "The Weeknd")),
                .failed(trackID: "lights"),
            ]
        }
    }
}
