import AltuneDownload
import os

enum DownloadsComposition {
    private static let logger = Logger(subsystem: "com.altune.app.native", category: "downloads")

    @MainActor
    static func live(_ server: LiveDownloads.Server, hooks: DownloadHooks) -> DownloadsService {
        LiveDownloads.service(server, hooks: hooks) {
            logger.warning("\($0, privacy: .public)")
        }
    }
}
