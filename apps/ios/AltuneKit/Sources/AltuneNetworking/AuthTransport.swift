import Foundation
import OpenAPIURLSession

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

public enum AuthTransport {
    public static let requestTimeoutSeconds: TimeInterval = 10
    /// What the event outbox waits for one send: short, so a send started as the app goes to the
    /// background ends before iOS stops the app.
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
    ) -> URLSessionTransport {
        URLSessionTransport(
            configuration: .init(session: makeSession(timeoutSeconds: timeoutSeconds)))
    }
}
