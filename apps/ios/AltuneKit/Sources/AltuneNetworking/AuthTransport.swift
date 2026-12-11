import Foundation
import OpenAPIRuntime
import OpenAPIURLSession

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

public enum AuthTransport {
    public static let requestTimeoutSeconds: TimeInterval = 10
    public static let telemetryTimeoutSeconds: TimeInterval = 5

    public static func makeSession(
        timeoutSeconds: TimeInterval = requestTimeoutSeconds
    ) -> URLSession {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.timeoutIntervalForRequest = timeoutSeconds
        configuration.timeoutIntervalForResource = timeoutSeconds
        return URLSession(configuration: configuration)
    }

    public static func makeTransport(
        timeoutSeconds: TimeInterval = requestTimeoutSeconds
    ) -> CorrelatedTransport {
        CorrelatedTransport(
            wrapping: URLSessionTransport(
                configuration: .init(session: makeSession(timeoutSeconds: timeoutSeconds))))
    }
}
