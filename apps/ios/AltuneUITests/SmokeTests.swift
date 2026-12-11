import XCTest

@MainActor
final class SmokeTests: XCTestCase {
    private static let waitSeconds: TimeInterval = 30
    private static let tabTitles = ["Discover", "Library", "Settings"]
    private static let recoveryLink =
        "altune-native://auth/recovery?token_hash=fixture-hash&type=recovery"

    override func setUp() {
        continueAfterFailure = false
    }

    func testLaunchesToTheTabBarAndSwitchesTabs() {
        let app = launch(fixture: "signed-in")
        for title in Self.tabTitles {
            let tab = app.tabBars.buttons[title]
            expect(tab, "the \(title) tab")
            tab.tap()
            expect(app.staticTexts[title], "the \(title) screen")
        }
    }

    func testReachesTheSignInFields() {
        let app = launch(fixture: "signed-out")
        let email = app.textFields["Email"]
        expect(email, "the email field")
        email.tap()
        email.typeText("listener@altune.test")
        XCTAssertEqual(email.value as? String, "listener@altune.test")
        expect(app.secureTextFields["Password"], "the password field")
        expect(app.buttons["Sign in"].firstMatch, "the sign in button")
    }

    func testOpensTheFullPlayerFromTheMiniPlayer() {
        let app = launch(fixture: "signed-in", player: "playing")
        tap("mini-player", in: app)
        expect(element("player-scrubber", in: app), "the full player")

        tap("player-control", in: app)
        let control = element("player-control", in: app)
        expect(control, "the play button")
        XCTAssertEqual(control.label, "Play", "pausing should leave the button offering Play")

        tap("player-close", in: app)
        expect(element("mini-player", in: app), "the mini player")
    }

    func testOpensTheNewPasswordScreenFromALink() {
        let app = launch(fixture: "signed-out", openURL: Self.recoveryLink)
        expect(app.staticTexts["Choose a new password"], "the new-password screen")
    }

    private func element(_ identifier: String, in app: XCUIApplication) -> XCUIElement {
        app.descendants(matching: .any).matching(identifier: identifier).firstMatch
    }

    private func tap(_ identifier: String, in app: XCUIApplication) {
        let target = element(identifier, in: app)
        expect(target, identifier)
        target.tap()
    }

    private func expect(_ element: XCUIElement, _ what: String) {
        XCTAssertTrue(
            element.waitForExistence(timeout: Self.waitSeconds), "\(what) did not appear")
    }

    private func launch(
        fixture: String,
        player: String? = nil,
        openURL: String? = nil
    ) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchEnvironment["ALTUNE_UI_FIXTURE"] = fixture
        if let player { app.launchEnvironment["ALTUNE_UI_PLAYER"] = player }
        if let openURL { app.launchEnvironment["ALTUNE_UI_OPEN_URL"] = openURL }
        app.launch()
        return app
    }
}
