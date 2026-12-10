import XCTest

@MainActor
final class ScreenCaptureTests: XCTestCase {
    private static let fixtureVariable = "ALTUNE_UI_FIXTURE"
    private static let appearanceVariable = "ALTUNE_UI_APPEARANCE"
    private static let appearances = ["Light", "Dark"]
    private static let tabTitles = ["Discover", "Library", "Settings"]
    private static let waitSeconds: TimeInterval = 15

    override func setUp() {
        continueAfterFailure = false
    }

    func testCapturesTheSignInScreen() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-out", appearance: appearance)
            XCTAssertTrue(
                app.staticTexts["Sign in to Altune"].waitForExistence(timeout: Self.waitSeconds),
                "the sign-in screen did not appear in \(appearance)"
            )
            capture("sign-in", appearance: appearance)
            app.terminate()
        }
    }

    func testCapturesEveryTab() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-in", appearance: appearance)
            for (index, title) in Self.tabTitles.enumerated() {
                let tab = app.tabBars.buttons[title]
                XCTAssertTrue(
                    tab.waitForExistence(timeout: Self.waitSeconds),
                    "the \(title) tab did not appear in \(appearance)"
                )
                tab.tap()
                XCTAssertTrue(
                    app.staticTexts[title].waitForExistence(timeout: Self.waitSeconds),
                    "the \(title) screen did not appear in \(appearance)"
                )
                capture("\(index + 1)-\(title.lowercased())", appearance: appearance)
            }
            app.terminate()
        }
    }

    private func launch(fixture: String, appearance: String) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchEnvironment[Self.fixtureVariable] = fixture
        app.launchEnvironment[Self.appearanceVariable] = appearance.lowercased()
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
