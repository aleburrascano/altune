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
        ] {
            try await capture(screen) { _ in
                let services = CaptureFixtures.services(downloads: scene)
                return Shot(DownloadsSheet(service: services.downloads).appEnvironment(services))
            }
        }
    }

    func testCapturesARefusedRetry() async throws {
        for (screen, refusal) in [
            ("downloads-list-retry-refused", RetryRefusal.coolingDown),
            ("downloads-list-retry-song-gone", .notFound),
        ] {
            try await capture(screen) { _ in
                let services = CaptureFixtures.services(downloads: "mixed")
                let store = services.downloads.store
                let failed = try XCTUnwrap(
                    store.state.lifecycle.items.first { $0.phase == .failed },
                    "the mixed scene has no failed download")
                store.send(.retrySent(trackID: failed.trackID))
                store.send(.retryRefused(trackID: failed.trackID, refusal: refusal))
                return Shot(DownloadsSheet(service: services.downloads).appEnvironment(services))
            }
        }
    }
}
