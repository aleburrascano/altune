import Foundation
import HTTPTypes
import OpenAPIRuntime

public struct RefusedByServer: Error, Equatable, Sendable {
    public let status: Int

    public init(status: Int) {
        self.status = status
    }
}

public struct RefusalMiddleware: ClientMiddleware {
    public init() {}

    public func intercept(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String,
        next: @Sendable (HTTPRequest, HTTPBody?, URL) async throws -> (HTTPResponse, HTTPBody?)
    ) async throws -> (HTTPResponse, HTTPBody?) {
        let (response, responseBody) = try await next(request, body, baseURL)
        guard response.status.kind == .successful else {
            throw RefusedByServer(status: response.status.code)
        }
        return (response, responseBody)
    }
}
