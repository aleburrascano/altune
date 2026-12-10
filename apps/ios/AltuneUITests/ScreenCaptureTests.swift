import XCTest

@MainActor
final class ScreenCaptureTests: XCTestCase {
    private static let fixtureVariable = "ALTUNE_UI_FIXTURE"
    private static let appearanceVariable = "ALTUNE_UI_APPEARANCE"
    private static let openURLVariable = "ALTUNE_UI_OPEN_URL"
    private static let downloadsVariable = "ALTUNE_UI_DOWNLOADS"
    private static let appearances = ["Light", "Dark"]
    private static let tabTitles = ["Discover", "Library", "Settings"]
    private static let waitSeconds: TimeInterval = 15
    private static let maximumSwipes = 5
    private static let maximumBannerHeight: CGFloat = 200
    private static let signInTagline = "Welcome back."
    private static let signUpTagline = "Every track you own, in one place."
    private static let recoveryLink =
        "altune-native://auth/recovery?token_hash=fixture-hash&type=recovery"
    private static let expiredLink = "altune-native://auth/recovery?error_code=otp_expired"

    override func setUp() {
        continueAfterFailure = false
    }

    func testCapturesTheSignInScreen() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-out", appearance: appearance)
            expect(app.staticTexts[Self.signInTagline], "the sign-in screen", appearance)
            capture("sign-in", appearance: appearance)
            app.terminate()
        }
    }

    func testCapturesSignUpAndItsConfirmationNotice() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-out", appearance: appearance)
            expect(app.staticTexts[Self.signInTagline], "the sign-in screen", appearance)
            app.buttons["No account? Sign up"].firstMatch.tap()
            expect(app.staticTexts[Self.signUpTagline], "the sign-up screen", appearance)
            capture("sign-up", appearance: appearance)

            app.textFields["Email"].tap()
            app.textFields["Email"].typeText("new@altune.test")
            app.buttons["Show password"].firstMatch.tap()
            app.buttons["Show password"].firstMatch.tap()
            type("Passw0rd!x", into: app.textFields["Password"])
            type("Passw0rd!x", into: app.textFields["Confirm password"])
            app.textFields["Confirm password"].typeText("\n")

            expect(app.staticTexts["Check your email"], "the confirmation notice", appearance)
            capture("sign-up-check-email", appearance: appearance)
            app.buttons["Back to sign in"].firstMatch.tap()
            expect(app.staticTexts[Self.signInTagline], "the sign-in screen again", appearance)
            app.terminate()
        }
    }

    func testCapturesForgotPasswordAndItsSentNotice() {
        for appearance in Self.appearances {
            let app = launch(fixture: "signed-out", appearance: appearance)
            expect(app.staticTexts[Self.signInTagline], "the sign-in screen", appearance)
            app.buttons["Forgot password?"].tap()
            expect(app.staticTexts["Reset your password"], "the forgot screen", appearance)
            capture("forgot-password", appearance: appearance)

            app.textFields["Email"].tap()
            app.textFields["Email"].typeText("listener@altune.test\n")

            expect(app.staticTexts["Check your email"], "the reset-sent notice", appearance)
            let banner = app.descendants(matching: .any)
                .matching(NSPredicate(format: "label BEGINSWITH %@", "If an account exists"))
                .firstMatch
            expect(banner, "the reset-sent banner", appearance)
            XCTAssertLessThan(
                banner.frame.height, Self.maximumBannerHeight,
                "the banner must be as tall as its text, not as tall as the screen")
            capture("forgot-password-sent", appearance: appearance)
            app.terminate()
        }
    }

    func testCapturesTheNewPasswordScreenOpenedByARecoveryLink() {
        for appearance in Self.appearances {
            let app = launch(
                fixture: "signed-out", appearance: appearance, openURL: Self.recoveryLink)
            expect(app.staticTexts["Choose a new password"], "the new-password screen", appearance)
            capture("set-new-password", appearance: appearance)
            app.terminate()
        }
    }

    func testCapturesTheNoticeForALinkThatIsNotValid() {
        for appearance in Self.appearances {
            let app = launch(
                fixture: "signed-out", appearance: appearance, openURL: Self.expiredLink)
            expect(app.staticTexts["This link isn't valid"], "the invalid-link notice", appearance)
            capture("invalid-link", appearance: appearance)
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

    private func type(_ text: String, into field: XCUIElement) {
        XCTAssertTrue(field.waitForExistence(timeout: Self.waitSeconds), "no field to type into")
        field.tap()
        field.typeText(text)
        XCTAssertEqual(field.value as? String, text, "the field did not keep what was typed")
    }

    private func expect(_ element: XCUIElement, _ what: String, _ appearance: String) {
        XCTAssertTrue(
            element.waitForExistence(timeout: Self.waitSeconds),
            "\(what) did not appear in \(appearance)"
        )
    }

    private func launch(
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

    private func capture(_ screen: String, appearance: String) {
        let attachment = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        attachment.name = "\(screen)-\(appearance.lowercased())"
        attachment.lifetime = .keepAlways
        add(attachment)
    }
}
