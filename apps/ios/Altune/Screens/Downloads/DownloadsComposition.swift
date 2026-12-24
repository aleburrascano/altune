import AltuneDownload
import AltuneShared
import Foundation
import OpenAPIRuntime
import os

enum DownloadsComposition {
    private static let logger = Logger(subsystem: "com.altune.app.native", category: "downloads")

    struct Hooks {
        let onAudioReplaced: @MainActor @Sendable (TrackID) -> Void
        let onSettled: @MainActor (TrackID, EndReport) -> Void
        let onStateChanged: @MainActor (DownloadsService.StateSource) -> @MainActor (Bool) -> Void
    }

    @MainActor
    static func live(
        baseURL: URL,
        transport: any ClientTransport,
        tokens: any AccessTokenSource,
        invalidator: LibraryInvalidator,
        hooks: Hooks
    ) -> DownloadsService {
        let warn: @Sendable (String) -> Void = { logger.warning("\($0, privacy: .public)") }
        let service = DownloadsService(
            DownloadsService.Dependencies(
                stream: EventStream.Dependencies(
                    opener: URLSessionStreamOpener(
                        serverURL: baseURL, tokens: tokens, session: .shared),
                    timers: SystemTimers(),
                    random: { Double.random(in: 0..<1) },
                    now: { Date() }
                ),
                acquisition: OpenAPIAcquisition(
                    client: LiveDownloads.client(
                        serverURL: baseURL, transport: transport, tokens: tokens),
                    warn: warn),
                onLibraryChanged: { invalidator.invalidate() },
                onAudioReplaced: hooks.onAudioReplaced,
                warn: warn
            )
        )
        service.onSettled = hooks.onSettled
        service.onStateChanged = hooks.onStateChanged
        return service
    }
}
