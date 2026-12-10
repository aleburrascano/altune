import AltuneAuth
import AltuneDownload
import AltuneNetworking
import AltuneSearch
import AltuneShared
import Foundation
import SwiftUI

struct AppServices {
    let authModel: AuthModel
    let search: SearchFeature
    let downloads: DownloadsService
    let libraryInvalidator: LibraryInvalidator
}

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
        makeServices(environment: environment).authModel
    }

    @MainActor
    static func makeServices(environment: [String: String]) -> AppServices {
        #if DEBUG
            if case .fixture(let signedIn) = launchMode(environment: environment) {
                let invalidator = LibraryInvalidator()
                return AppServices(
                    authModel: FixtureAuth.makeModel(signedIn: signedIn),
                    search: FixtureSearch.makeFeature(),
                    downloads: FixtureDownloads.makeService(
                        environment: environment, invalidator: invalidator),
                    libraryInvalidator: invalidator
                )
            }
        #endif
        return makeLiveServices(environment: environment)
    }

    @MainActor
    private static func makeLiveServices(environment: [String: String]) -> AppServices {
        let baseURL = AppConfig.apiBaseURL(environment: environment)
        let transport = AuthTransport.makeTransport()
        let clock = SystemWallClock()
        let service = AuthService(
            server: OpenAPIAuthServer(serverURL: baseURL, transport: transport),
            store: KeychainSessionStore(),
            clock: clock,
            verifiers: KeychainVerifierStore(),
            linkHost: AppConfig.authLinkHost
        )
        let invalidator = LibraryInvalidator()
        return AppServices(
            authModel: AuthModel(service: service),
            search: LiveSearch.feature(
                serverURL: baseURL, transport: transport, tokens: service, clock: clock),
            downloads: DownloadsComposition.live(
                baseURL: baseURL, tokens: service, invalidator: invalidator),
            libraryInvalidator: invalidator
        )
    }

    static let launchLinkVariable = "ALTUNE_UI_OPEN_URL"

    static func launchLink(environment: [String: String]) -> URL? {
        #if DEBUG
            return environment[launchLinkVariable].flatMap { URL(string: $0) }
        #else
            return nil
        #endif
    }
}
