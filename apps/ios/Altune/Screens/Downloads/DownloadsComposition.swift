import AltuneDownload
import AltuneShared
import Foundation
import os

enum DownloadsComposition {
    private static let logger = Logger(subsystem: "com.altune.app.native", category: "downloads")

    /// The service of one signed-in account. The library changes it reports go to `invalidator`.
    @MainActor
    static func live(
        baseURL: URL,
        tokens: any AccessTokenSource,
        invalidator: LibraryInvalidator,
        onAudioReplaced: @escaping @MainActor @Sendable (String) -> Void
    ) -> DownloadsService {
        DownloadsService(
            DownloadsService.Dependencies(
                stream: EventStream.Dependencies(
                    opener: URLSessionStreamOpener(baseURL: baseURL, tokens: tokens),
                    scheduler: SystemScheduler(),
                    random: { Double.random(in: 0..<1) },
                    now: { Date() }
                ),
                acquisition: URLSessionAcquisition(baseURL: baseURL, tokens: tokens),
                onLibraryChanged: { invalidator.invalidate() },
                onAudioReplaced: onAudioReplaced,
                warn: { logger.warning("\($0, privacy: .public)") }
            )
        )
    }
}
