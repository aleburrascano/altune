import AltuneShared
import Foundation
import HTTPTypes
import OpenAPIRuntime

extension HTTPField.Name {
    static let correlationID: HTTPField.Name = {
        guard let name = HTTPField.Name(CorrelationScope.headerName) else {
            preconditionFailure("the correlation header is a valid HTTP field name")
        }
        return name
    }()
}

public struct CorrelationMiddleware: ClientMiddleware {
    public init() {}

    public func intercept(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String,
        next: @Sendable (HTTPRequest, HTTPBody?, URL) async throws -> (HTTPResponse, HTTPBody?)
    ) async throws -> (HTTPResponse, HTTPBody?) {
        var request = request
        request.headerFields[.correlationID] = CorrelationScope.idForRequest()
        return try await next(request, body, baseURL)
    }
}

public struct CorrelatedTransport: ClientTransport {
    private let wrapped: any ClientTransport
    private let middleware = CorrelationMiddleware()

    public init(wrapping wrapped: any ClientTransport) {
        self.wrapped = wrapped
    }

    public func send(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String
    ) async throws -> (HTTPResponse, HTTPBody?) {
        let wrapped = wrapped
        return try await middleware.intercept(
            request, body: body, baseURL: baseURL, operationID: operationID
        ) { request, body, baseURL in
            try await wrapped.send(request, body: body, baseURL: baseURL, operationID: operationID)
        }
    }
}
