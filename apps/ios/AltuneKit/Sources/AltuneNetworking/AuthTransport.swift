import Foundation
import OpenAPIURLSession

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

public enum AuthTransport {
    public static let requestTimeoutSeconds: TimeInterval = 10

    public static func makeSession() -> URLSession {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.timeoutIntervalForRequest = requestTimeoutSeconds
        configuration.timeoutIntervalForResource = requestTimeoutSeconds
        return URLSession(configuration: configuration)
    }

    public static func makeTransport() -> URLSessionTransport {
        URLSessionTransport(configuration: .init(session: makeSession()))
    }
}
