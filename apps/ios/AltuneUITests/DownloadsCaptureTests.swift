import XCTest

@MainActor
final class DownloadsCaptureTests: CaptureTestCase {
    func testCapturesTheDownloadsBarInEachState() {
        let states = [
            ("finding", "Downloading \"Midnight City\". Finding source…"),
            ("downloading", "Downloading \"Midnight City\". Downloading…"),
            ("finishing", "Downloading \"Midnight City\". Finishing up…"),
            ("done", "Done. Done"),
            ("failed", "1 failed. Failed"),
        ]
        for appearance in Self.appearances {
            for (scene, spoken) in states {
                let app = launch(fixture: "signed-in", appearance: appearance, downloads: scene)
                let bar = element("downloads-bar", in: app)
                expect(bar, "the downloads bar for \(scene)", appearance)
                XCTAssertTrue(
                    bar.label.hasPrefix(spoken),
                    "the \(scene) bar said \(bar.label) in \(appearance)")
                capture("downloads-bar-\(scene)", appearance: appearance)
                app.terminate()
            }
        }
    }

    func testCapturesTheDownloadsListAndARefusedRetry() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-in", appearance: appearance, downloads: "mixed")
            tap("downloads-bar", in: app, appearance: appearance)
            wait(for: "download-row-Blinding Lights", in: app, appearance: appearance)
            capture("downloads-list", appearance: appearance)

            tap("retry-button", in: app, appearance: appearance)
            wait(for: "retry-refusal", in: app, appearance: appearance)
            capture("downloads-list-retry-refused", appearance: appearance)
            tap("downloads-close", in: app, appearance: appearance)
            app.terminate()
        }
    }

    func testShowsNoBarWhenNothingIsDownloading() {
        let app = launch(fixture: "signed-in", appearance: "Light")
        expect(app.tabBars.buttons["Discover"], "the tab bar", "Light")
        XCTAssertFalse(element("downloads-bar", in: app).exists, "an idle app shows no bar")
        app.terminate()
    }
}
