import AltuneDownload
import SwiftUI
import XCTest

@testable import Altune

@MainActor
final class DownloadsCaptureTests: CaptureTestCase {
    func testCapturesTheDownloadsList() async throws {
        try await capture("downloads-list") { _ in
            let services = CaptureFixtures.services(downloads: "mixed")
            return Shot(DownloadsSheet(service: services.downloads).appEnvironment(services))
        }
    }

    func testCapturesFailedSongsThatCanBeDismissed() async throws {
        for (screen, scene) in [
            ("downloads-list-one-failed", "failed"),
            ("downloads-list-three-failed", "threeFailed"),
            ("downloads-list-retry-refused", "retryRefused"),
            ("downloads-list-retry-song-gone", "songGone"),
        ] {
            try await capture(screen) { _ in
                let services = CaptureFixtures.services(downloads: scene)
                return Shot(DownloadsSheet(service: services.downloads).appEnvironment(services))
            }
        }
    }
}
