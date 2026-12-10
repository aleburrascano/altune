import XCTest

@MainActor
final class ScreenCaptureTests: XCTestCase {
    private static let fixtureVariable = "ALTUNE_UI_FIXTURE"
    private static let appearanceVariable = "ALTUNE_UI_APPEARANCE"
    private static let appearances = ["Light", "Dark"]
    private static let tabTitles = ["Discover", "Library", "Settings"]
    private static let waitSeconds: TimeInterval = 15
    private static let maximumSwipes = 5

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

    func testCapturesTheSearchScreens() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-in", appearance: appearance)

            tap("recent-daft punk", in: app, appearance: appearance)
            wait(for: "hit-album-Discovery", in: app, appearance: appearance)
            capture("search-results", appearance: appearance)

            tap("versions-Lost Tape", in: app, appearance: appearance, scrollingIfNeeded: true)
            wait(for: "versions-close", in: app, appearance: appearance)
            capture("search-versions", appearance: appearance)
            tap("versions-close", in: app, appearance: appearance)

            tap("hit-album-Discovery", in: app, appearance: appearance, scrollingIfNeeded: true)
            wait(for: "save-all", in: app, appearance: appearance)
            capture("search-album", appearance: appearance)
            goBack(app)

            tap("hit-track-Get Lucky", in: app, appearance: appearance, scrollingIfNeeded: true)
            wait(for: "wrong-album", in: app, appearance: appearance)
            capture("search-track", appearance: appearance)
            goBack(app)

            tap("hit-artist-Daft Punk", in: app, appearance: appearance, scrollingIfNeeded: true)
            tap("unreleased-see-all", in: app, appearance: appearance, scrollingIfNeeded: true)
            wait(for: "versions-Lost Tape", in: app, appearance: appearance)
            capture("search-unreleased", appearance: appearance)
            app.terminate()
        }
    }

    private func element(_ identifier: String, in app: XCUIApplication) -> XCUIElement {
        app.descendants(matching: .any).matching(identifier: identifier).firstMatch
    }

    private func wait(for identifier: String, in app: XCUIApplication, appearance: String) {
        XCTAssertTrue(
            element(identifier, in: app).waitForExistence(timeout: Self.waitSeconds),
            "\(identifier) did not appear in \(appearance)"
        )
    }

    private func tap(
        _ identifier: String,
        in app: XCUIApplication,
        appearance: String,
        scrollingIfNeeded: Bool = false
    ) {
        wait(for: identifier, in: app, appearance: appearance)
        let target = element(identifier, in: app)
        if scrollingIfNeeded {
            var swipes = 0
            while !target.isHittable && swipes < Self.maximumSwipes {
                app.swipeUp()
                swipes += 1
            }
        }
        target.tap()
    }

    private func goBack(_ app: XCUIApplication) {
        app.navigationBars.buttons.element(boundBy: 0).tap()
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
