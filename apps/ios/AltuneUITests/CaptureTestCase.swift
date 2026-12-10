import XCTest

/// What every screen-capture test shares: launching the app on its fixtures in light or dark,
/// waiting for a screen by its accessibility identifier, and attaching a screenshot.
@MainActor
class CaptureTestCase: XCTestCase {
    static let fixtureVariable = "ALTUNE_UI_FIXTURE"
    static let appearanceVariable = "ALTUNE_UI_APPEARANCE"
    static let openURLVariable = "ALTUNE_UI_OPEN_URL"
    static let downloadsVariable = "ALTUNE_UI_DOWNLOADS"
    static let appearances = ["Light", "Dark"]
    static let waitSeconds: TimeInterval = 15
    static let maximumSwipes = 5

    override func setUp() {
        continueAfterFailure = false
    }

    func openTab(_ title: String, in app: XCUIApplication, appearance: String) {
        let tab = app.tabBars.buttons[title]
        XCTAssertTrue(
            tab.waitForExistence(timeout: Self.waitSeconds),
            "the \(title) tab did not appear in \(appearance)"
        )
        tab.tap()
    }

    func element(_ identifier: String, in app: XCUIApplication) -> XCUIElement {
        app.descendants(matching: .any).matching(identifier: identifier).firstMatch
    }

    func wait(for identifier: String, in app: XCUIApplication, appearance: String) {
        XCTAssertTrue(
            element(identifier, in: app).waitForExistence(timeout: Self.waitSeconds),
            "\(identifier) did not appear in \(appearance)"
        )
    }

    func tap(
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

    func goBack(_ app: XCUIApplication) {
        app.navigationBars.buttons.element(boundBy: 0).tap()
    }

    func type(_ text: String, into field: XCUIElement) {
        XCTAssertTrue(field.waitForExistence(timeout: Self.waitSeconds), "no field to type into")
        field.tap()
        field.typeText(text)
        XCTAssertEqual(field.value as? String, text, "the field did not keep what was typed")
    }

    func expect(_ element: XCUIElement, _ what: String, _ appearance: String) {
        XCTAssertTrue(
            element.waitForExistence(timeout: Self.waitSeconds),
            "\(what) did not appear in \(appearance)"
        )
    }

    func launch(
        fixture: String,
        appearance: String,
        openURL: String? = nil,
        downloads: String? = nil
    ) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchEnvironment[Self.fixtureVariable] = fixture
        if let downloads { app.launchEnvironment[Self.downloadsVariable] = downloads }
        app.launchEnvironment[Self.appearanceVariable] = appearance.lowercased()
        if let openURL { app.launchEnvironment[Self.openURLVariable] = openURL }
        app.launch()
        return app
    }

    func capture(_ screen: String, appearance: String) {
        let attachment = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        attachment.name = "\(screen)-\(appearance.lowercased())"
        attachment.lifetime = .keepAlways
        add(attachment)
    }
}
