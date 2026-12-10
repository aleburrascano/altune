import Testing

@testable import Altune

@MainActor
struct AppCompositionTests {
    @Test("without a fixture the app is live")
    func liveByDefault() {
        #expect(AppComposition.launchMode(environment: [:]) == .live)
    }

    @Test("the signed-in fixture starts signed in, the signed-out fixture does not")
    func fixtures() {
        let signedIn = [AppComposition.fixtureVariable: AppComposition.signedInFixture]
        let signedOut = [AppComposition.fixtureVariable: AppComposition.signedOutFixture]

        #expect(AppComposition.launchMode(environment: signedIn) == .fixture(signedIn: true))
        #expect(AppComposition.launchMode(environment: signedOut) == .fixture(signedIn: false))
    }

    @Test("the appearance variable forces light or dark, and nothing else does")
    func appearance() {
        let key = AppComposition.appearanceVariable

        #expect(AppComposition.colorScheme(environment: [key: "dark"]) == .dark)
        #expect(AppComposition.colorScheme(environment: [key: "light"]) == .light)
        #expect(AppComposition.colorScheme(environment: [key: "sepia"]) == nil)
        #expect(AppComposition.colorScheme(environment: [:]) == nil)
    }

    @Test("a launch link comes only from the Debug variable")
    func launchLink() {
        let key = AppComposition.launchLinkVariable

        #expect(
            AppComposition.launchLink(environment: [key: "altune-native://auth/recovery"])?
                .scheme == "altune-native")
        #expect(AppComposition.launchLink(environment: [:]) == nil)
    }

    @Test("the signed-in fixture restores the fixture listener without any network")
    func signedInFixtureRestores() async {
        let model = AppComposition.makeAuthModel(
            environment: [AppComposition.fixtureVariable: AppComposition.signedInFixture]
        )

        await model.restore()

        guard case .signedIn(let user) = model.phase else {
            Issue.record("expected the signed-in phase, got \(model.phase)")
            return
        }
        #expect(user.email == FixtureAuth.email)
    }

    @Test("the signed-out fixture restores to the sign-in screen")
    func signedOutFixtureRestores() async {
        let model = AppComposition.makeAuthModel(
            environment: [AppComposition.fixtureVariable: AppComposition.signedOutFixture]
        )

        await model.restore()

        #expect(model.phase == .signedOut)
    }
}
