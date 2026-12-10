import AltuneAuth
import AltuneNetworking
import AltuneShared
import Foundation
import SwiftUI

enum LaunchMode: Equatable {
    case live
    case fixture(signedIn: Bool)
}

enum AppComposition {
    static let fixtureVariable = "ALTUNE_UI_FIXTURE"
    static let signedInFixture = "signed-in"
    static let signedOutFixture = "signed-out"

    static func launchMode(environment: [String: String]) -> LaunchMode {
        switch environment[fixtureVariable] {
        case nil:
            return .live
        case signedInFixture:
            return .fixture(signedIn: true)
        case signedOutFixture:
            return .fixture(signedIn: false)
        case let other?:
            fatalError(
                "\(fixtureVariable) is \(other); it must be \(signedInFixture) or \(signedOutFixture)"
            )
        }
    }

    static let appearanceVariable = "ALTUNE_UI_APPEARANCE"

    static func colorScheme(environment: [String: String]) -> ColorScheme? {
        #if DEBUG
            switch environment[appearanceVariable] {
            case "light": return .light
            case "dark": return .dark
            default: return nil
            }
        #else
            return nil
        #endif
    }

    @MainActor
    static func makeAuthModel(environment: [String: String]) -> AuthModel {
        #if DEBUG
            if case .fixture(let signedIn) = launchMode(environment: environment) {
                return FixtureAuth.makeModel(signedIn: signedIn)
            }
        #endif
        return makeLiveAuthModel(environment: environment)
    }

    @MainActor
    private static func makeLiveAuthModel(environment: [String: String]) -> AuthModel {
        let baseURL = AppConfig.apiBaseURL(environment: environment)
        let server = OpenAPIAuthServer(serverURL: baseURL, transport: AuthTransport.makeTransport())
        let service = AuthService(
            server: server,
            store: KeychainSessionStore(),
            clock: SystemWallClock()
        )
        return AuthModel(service: service)
    }
}
