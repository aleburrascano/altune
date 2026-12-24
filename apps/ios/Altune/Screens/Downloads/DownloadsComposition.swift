import AltuneDownload
import AltuneShared
import Foundation
import os

enum DownloadsComposition {
    private static let logger = Logger(subsystem: "com.altune.app.native", category: "downloads")

    @MainActor
    static func live(
        _ server: LiveDownloads.Server, clock: any WallClock, hooks: DownloadHooks
    ) -> DownloadsService {
        let device = LiveDownloads.Device(
            session: .shared, clock: clock, timers: SystemTimers(),
            warn: { logger.warning("\($0, privacy: .public)") })
        return LiveDownloads.service(server, on: device, hooks: hooks)
    }
}
