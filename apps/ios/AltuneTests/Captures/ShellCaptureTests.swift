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
        ("done", "Done. Done"),
        ("failed", "1 failed. Failed"),
    ]

    func testCapturesEveryTab() async throws {
        for (index, tab) in AppTab.allCases.enumerated() {
            try await capture("\(index + 1)-\(tab.title.lowercased())") { _ in
                let services = CaptureFixtures.services()
                return Shot(CaptureFixtures.shell(services, tab: tab))
            }
        }
    }

    func testCapturesTheMiniPlayer() async throws {
        try await capture("player-mini") { _ in
            let services = CaptureFixtures.services(playing: true)
            return Shot(
                CaptureFixtures.shell(services),
                ready: { CaptureFixtures.isPlaying(services) })
        }
    }

    func testCapturesTheDownloadsBarInEachState() async throws {
        for (scene, spoken) in Self.barStates {
            try await capture("downloads-bar-\(scene)") { _ in
                let services = CaptureFixtures.services(downloads: scene)
                let items = services.downloads.store.state.lifecycle.items
                XCTAssertFalse(items.isEmpty, "the \(scene) scene has no download to show")
                let display = BarDisplay(items)
                XCTAssertEqual("\(display.heading). \(display.label)", spoken)
                return Shot(CaptureFixtures.shell(services), settling: .moving)
            }
        }
    }

    func testShowsNoBarWhenNothingIsDownloading() {
        let services = CaptureFixtures.services()

        XCTAssertTrue(
            services.downloads.store.state.lifecycle.items.isEmpty,
            "an idle app follows no download, so it shows no bar")
    }
}
