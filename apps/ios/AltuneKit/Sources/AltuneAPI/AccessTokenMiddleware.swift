import AltuneShared
import Foundation
import HTTPTypes
import OpenAPIRuntime

public struct AccessTokenMiddleware: ClientMiddleware {
    private let tokens: any AccessTokenSource

    public init(tokens: any AccessTokenSource) {
        self.tokens = tokens
    }

    public func intercept(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String,
        next: @Sendable (HTTPRequest, HTTPBody?, URL) async throws -> (HTTPResponse, HTTPBody?)
    ) async throws -> (HTTPResponse, HTTPBody?) {
        var request = request
        if let token = await tokens.accessToken() {
            request.headerFields[.authorization] = "Bearer \(token)"
        }
        return try await next(request, body, baseURL)
    }
}
