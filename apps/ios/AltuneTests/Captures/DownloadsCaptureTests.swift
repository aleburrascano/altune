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

    func testCapturesTheListInEachOfItsStates() async throws {
        for (screen, scene) in [
            ("downloads-list-done", "done"),
            ("downloads-list-one-failed", "failed"),
            ("downloads-list-three-failed", "threeFailed"),
            ("downloads-list-retry-refused", "retryRefused"),
            ("downloads-list-retry-track-gone", "trackGone"),
            ("downloads-list-retry-waits", "retryWaits"),
            ("downloads-list-replace-failed", "replaceFailed"),
            ("downloads-list-interrupted", "interrupted"),
            ("downloads-list-more", "more"),
        ] {
            try await capture(screen) { _ in
                let services = CaptureFixtures.services(downloads: scene)
                return Shot(DownloadsSheet(service: services.downloads).appEnvironment(services))
            }
        }
    }

    func testCapturesTheInterruptedNoticeInTheBar() async throws {
        try await capture("downloads-bar-interrupted") { _ in
            let services = CaptureFixtures.services(downloads: "interrupted")
            XCTAssertTrue(services.downloads.state.isInterrupted)
            return Shot(DownloadsBar().appEnvironment(services), settling: .moving)
        }
    }

    func testCapturesTheBarWhenThereAreMoreDownloads() async throws {
        try await capture("downloads-bar-more") { _ in
            let services = CaptureFixtures.services(downloads: "more")
            XCTAssertNotNil(services.downloads.state.moreText)
            return Shot(DownloadsBar().appEnvironment(services), settling: .moving)
        }
    }
}
