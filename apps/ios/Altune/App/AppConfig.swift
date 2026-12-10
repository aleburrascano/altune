import AltuneAuth
import Foundation

enum AppConfig {
    static let authLinkScheme = "altune-native"
    static let authLinkHost = AuthLinkHost(scheme: authLinkScheme)

    static let apiBaseURLVariable = "ALTUNE_API_URL"

    static let productionAPIBaseURL: URL = {
        guard let url = URL(string: "https://api.altune.app") else {
            fatalError("the production API address is not a valid URL")
        }
        return url
    }()

    static func apiBaseURL(environment: [String: String]) -> URL {
        guard let override = environment[apiBaseURLVariable] else { return productionAPIBaseURL }
        guard let url = URL(string: override), url.scheme != nil, url.host != nil else {
            fatalError("\(apiBaseURLVariable) is set to \(override), which is not an absolute URL")
        }
        return url
    }
}
