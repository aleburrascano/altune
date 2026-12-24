import Foundation
import HTTPTypes
import OpenAPIRuntime

public struct RefusedByServer: Error, Equatable, Sendable {
    public let status: Int
    public let code: String?

    public init(status: Int, code: String? = nil) {
        self.status = status
        self.code = code
    }

    public init?(from error: any Error) {
        let cause = (error as? ClientError)?.underlyingError ?? error
        guard let refusal = cause as? RefusedByServer else { return nil }
        self = refusal
    }
}

public struct RefusalMiddleware: ClientMiddleware {
    private struct Problem: Decodable {
        let code: String?
    }

    private static let longestProblemBytes = 65_536

    public init() {}

    private static func code(in body: HTTPBody?) async -> String? {
        guard let body,
            let data = try? await Data(collecting: body, upTo: longestProblemBytes)
        else { return nil }
        return (try? JSONDecoder().decode(Problem.self, from: data))?.code
    }

    public func intercept(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String,
        next: @Sendable (HTTPRequest, HTTPBody?, URL) async throws -> (HTTPResponse, HTTPBody?)
    ) async throws -> (HTTPResponse, HTTPBody?) {
        let (response, responseBody) = try await next(request, body, baseURL)
        guard response.status.kind == .successful else {
            throw RefusedByServer(
                status: response.status.code, code: await Self.code(in: responseBody))
        }
        return (response, responseBody)
    }
}
