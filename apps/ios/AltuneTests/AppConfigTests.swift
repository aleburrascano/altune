import Foundation
import Testing

@testable import Altune

struct AppConfigTests {
    @Test("with nothing set the app talks to production")
    func defaultsToProduction() {
        let url = AppConfig.apiBaseURL(environment: [:])

        #expect(url.absoluteString == "https://api.altune.app")
    }

    @Test("an environment override points the app at another server")
    func overrideWins() {
        let url = AppConfig.apiBaseURL(environment: [
            AppConfig.apiBaseURLVariable: "https://staging.altune.test"
        ])

        #expect(url.absoluteString == "https://staging.altune.test")
    }
}
