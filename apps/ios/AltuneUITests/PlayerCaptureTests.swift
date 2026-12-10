import XCTest

/// Captures the player screens on a fake engine and fake servers: the mini player, the full
/// player, the queue, the lyrics and the options, in light and dark.
@MainActor
final class PlayerCaptureTests: XCTestCase {
    private static let appearances = ["Light", "Dark"]
    private static let waitSeconds: TimeInterval = 15

    override func setUp() {
        continueAfterFailure = false
    }

    func testCapturesTheMiniPlayer() {
        for appearance in Self.appearances {
            let app = launch(appearance: appearance)
            wait(for: "mini-player", in: app, appearance: appearance)
            capture("player-mini", appearance: appearance)
            app.terminate()
        }
    }

    func testCapturesTheFullPlayerQueueLyricsAndOptions() {
        for appearance in Self.appearances {
            let app = launch(appearance: appearance)

            tap("mini-player", in: app, appearance: appearance)
            wait(for: "player-scrubber", in: app, appearance: appearance)
            capture("player-full", appearance: appearance)

            tap("player-queue", in: app, appearance: appearance)
            wait(for: "queue-close", in: app, appearance: appearance)
            capture("player-queue", appearance: appearance)
            tap("queue-close", in: app, appearance: appearance)

            tap("player-lyrics", in: app, appearance: appearance)
            wait(for: "lyrics-synced", in: app, appearance: appearance)
            capture("player-lyrics", appearance: appearance)
            tap("lyrics-close", in: app, appearance: appearance)

            tap("player-options", in: app, appearance: appearance)
            wait(for: "player-options-close", in: app, appearance: appearance)
            capture("player-options", appearance: appearance)
            tap("player-options-close", in: app, appearance: appearance)

            tap("player-close", in: app, appearance: appearance)
            wait(for: "mini-player", in: app, appearance: appearance)
            app.terminate()
        }
    }

    func testPausingFromTheFullPlayerShowsPlay() {
        let app = launch(appearance: "Light")
        tap("mini-player", in: app, appearance: "Light")
        tap("player-control", in: app, appearance: "Light")
        let control = element("player-control", in: app)
        XCTAssertTrue(
            control.waitForExistence(timeout: Self.waitSeconds), "the play button disappeared")
        XCTAssertEqual(control.label, "Play", "pausing should leave the button offering Play")
    }

    // MARK: Helpers

    private func element(_ identifier: String, in app: XCUIApplication) -> XCUIElement {
        app.descendants(matching: .any).matching(identifier: identifier).firstMatch
    }

    private func wait(for identifier: String, in app: XCUIApplication, appearance: String) {
        XCTAssertTrue(
            element(identifier, in: app).waitForExistence(timeout: Self.waitSeconds),
            "\(identifier) did not appear in \(appearance)"
        )
    }

    private func tap(_ identifier: String, in app: XCUIApplication, appearance: String) {
        wait(for: identifier, in: app, appearance: appearance)
        element(identifier, in: app).tap()
    }

    private func launch(appearance: String) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchEnvironment["ALTUNE_UI_FIXTURE"] = "signed-in"
        app.launchEnvironment["ALTUNE_UI_PLAYER"] = "playing"
        app.launchEnvironment["ALTUNE_UI_APPEARANCE"] = appearance.lowercased()
        app.launch()
        return app
    }

    private func capture(_ screen: String, appearance: String) {
        let attachment = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        attachment.name = "\(screen)-\(appearance.lowercased())"
        attachment.lifetime = .keepAlways
        add(attachment)
    }
}
