import AltuneDownload
import SwiftUI
import XCTest

@testable import Altune

@MainActor
final class ShellCaptureTests: CaptureTestCase {
    private static let barStates = [
        ("finding", "Downloading \"Midnight City\". Finding source…"),
        ("downloading", "Downloading \"Midnight City\". Downloading…"),
        ("finishing", "Downloading \"Midnight City\". Finishing up…"),
        ("done", "Done"),
        ("failed", "1 failed"),
    ]

    func testCapturesEveryTab() async throws {
        for (index, tab) in AppTab.allCases.enumerated() {
            try await capture("\(index + 1)-\(tab.title.lowercased())") { _ in
                let services = CaptureFixtures.services()
                return await CaptureFixtures.shell(services, tab: tab)
            }
        }
    }

    func testCapturesTheMiniPlayer() async throws {
        try await capture("player-mini") { _ in
            let services = CaptureFixtures.services(playing: true)
            return await CaptureFixtures.shell(
                services, ready: { CaptureFixtures.isPlaying(services) })
        }
    }

    func testCapturesTheDownloadsBarInEachState() async throws {
        for (scene, spoken) in Self.barStates {
            try await capture("downloads-bar-\(scene)") { _ in
                let services = CaptureFixtures.services(downloads: scene)
                let display = try XCTUnwrap(
                    BarDisplay(services.downloads.store.state.items),
                    "the \(scene) scene has no download to show")
                XCTAssertEqual(display.spokenSummary, spoken)
                return await CaptureFixtures.shell(services, settling: .moving)
            }
        }
    }

    func testShowsNoBarWhenNothingIsDownloading() {
        let services = CaptureFixtures.services()

        XCTAssertTrue(
            services.downloads.store.state.items.isEmpty,
            "an idle app follows no download, so it shows no bar")
    }
}
