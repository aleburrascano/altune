import AltuneDownload
import AltuneShared
import Foundation
import OpenAPIRuntime
import os

enum DownloadsComposition {
    private static let logger = Logger(subsystem: "com.altune.app.native", category: "downloads")

    @MainActor
    static func live(
        baseURL: URL,
        transport: any ClientTransport,
        tokens: any AccessTokenSource,
        invalidator: LibraryInvalidator,
        onAudioReplaced: @escaping @MainActor @Sendable (String) -> Void,
        onSettled: @escaping @MainActor (ServerStatus) -> Void
    ) -> DownloadsService {
        let service = DownloadsService(
            DownloadsService.Dependencies(
                stream: EventStream.Dependencies(
                    opener: URLSessionStreamOpener(baseURL: baseURL, tokens: tokens),
                    scheduler: SystemScheduler(),
                    random: { Double.random(in: 0..<1) },
                    now: { Date() }
                ),
                acquisition: LiveAcquisition(
                    baseURL: baseURL, transport: transport, tokens: tokens),
                onLibraryChanged: { invalidator.invalidate() },
                onAudioReplaced: onAudioReplaced,
                warn: { logger.warning("\($0, privacy: .public)") }
            )
        )
        service.onSettled = onSettled
        return service
    }
}
