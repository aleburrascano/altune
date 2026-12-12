import AltuneOffline
import AltunePlayback
import AltunePlayerWiring
import AltuneShared
import Foundation
import os

enum OfflineComposition {
    private static let logger = Logger(subsystem: "com.altune.app.native", category: "offline")

    @MainActor
    static func live(
        urls: any AudioURLServer,
        clock: any WallClock,
        timers: any Timers,
        telemetry: TelemetryRecorder
    ) -> (controls: OfflineControls, session: OfflineSession)? {
        let store: DiskFileStore
        do {
            store = try DiskFileStore.applicationSupport()
        } catch {
            let reason = String(describing: error)
            logger.error("offline downloads are off: \(reason, privacy: .public)")
            return nil
        }
        let book = AudioURLBook(server: urls, clock: clock, timers: timers)
        let service = OfflineService(
            store: store,
            urls: BookedAudioURLs(dedicatedBook: book),
            downloader: URLSessionAudioDownloader(),
            clock: clock,
            random: { Double.random(in: 0..<1) }
        )
        service.onAttemptFailed = { trackID, failure, willRetry in
            let reason = failure.rawValue
            logger.warning(
                "download of \(trackID, privacy: .public) failed: \(reason, privacy: .public)"
            )
            logger.warning("download of \(trackID, privacy: .public) retries: \(willRetry)")
        }
        return (
            OfflineControls(service: service, telemetry: telemetry),
            OfflineSession(service: service)
        )
    }
}
