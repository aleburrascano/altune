import Foundation
import OpenAPIRuntime

extension Client {
    public static func forServer(
        at serverURL: URL,
        transport: any ClientTransport,
        middlewares: [any ClientMiddleware] = []
    ) -> Client {
        Client(
            serverURL: serverURL,
            configuration: Configuration(dateTranscoder: ServerDateTranscoder()),
            transport: transport,
            middlewares: middlewares
        )
    }
}

public struct ServerDateTranscoder: DateTranscoder {
    private let wholeSeconds: any DateTranscoder = .iso8601
    private let fractionalSeconds: any DateTranscoder = .iso8601WithFractionalSeconds

    public init() {}

    public func encode(_ date: Date) throws -> String {
        try wholeSeconds.encode(date)
    }

    public func decode(_ text: String) throws -> Date {
        let written = text.contains(".") ? fractionalSeconds : wholeSeconds
        return try written.decode(text)
    }
}
