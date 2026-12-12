import AltuneOffline
import AltunePlayback
import AltunePlayerWiring
import AltuneShared
import AltuneTelemetry
import Foundation
import os

enum OfflineComposition {
    private static let logger = Logger(subsystem: "com.altune.app.native", category: "offline")

    @MainActor
    static func live(
        urls: any AudioURLServer,
        clock: any WallClock,
        timers: any Timers,
        telemetry: TelemetryRecorder,
        authModel: AuthModel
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
        let session = OfflineSession(service: service)
        session.onChecked = { check in
            guard let opened = authModel.openedForSaved else { return }
            let result = check.verification
            telemetry.record(
                OfflineEvents.savedVerified(
                    opened.fork(), intact: result.intact,
                    failure: result.firstFailure.map(savedCause), errorPct: result.errorPct))
            telemetry.record(
                OfflineEvents.savedListShown(
                    opened, indexLoadMs: check.indexLoadMs, fileCheckMs: result.fileCheckMs))
        }
        return (OfflineControls(service: service, telemetry: telemetry), session)
    }

    private static func savedCause(_ failure: SavedFailure) -> EventSavedVerifiedFailureCause {
        switch failure {
        case .fileMissing: .fileMissing
        case .sizeMismatch: .sizeMismatch
        }
    }
}
