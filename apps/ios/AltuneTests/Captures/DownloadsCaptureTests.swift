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
        try await capture("downloads-list-retry-refused") { _ in
            let services = CaptureFixtures.services(downloads: "mixed")
            let failed = try XCTUnwrap(
                services.downloads.store.state.lifecycle.items.first { $0.phase == .failed },
                "the mixed scene has no failed download")
            let outcome = await services.downloads.retry(trackID: failed.trackID)
            guard case .refused(let reason) = outcome else {
                throw StageFailure(description: "the fixture should refuse a retry")
            }
            return Shot(
                DownloadsSheet(
                    service: services.downloads, shownRefusals: [failed.trackID: reason.message]
                )
                .appEnvironment(services))
        }
    }
}
