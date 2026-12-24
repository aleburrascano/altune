import Foundation
import HTTPTypes
import OpenAPIRuntime

struct StubTransport: ClientTransport {
    struct Sent: Equatable {
        let method: String
        let path: String
        let authorization: String?
    }

    enum Reply {
        case text(Int, String)
        case failure(any Error)

        static func wire(_ status: Int, _ body: some Encodable) -> Reply {
            .text(status, WireBody.encoded(body))
        }
    }

    let reply: Reply
    let sent = Recorder<Sent>()

    init(_ reply: Reply) {
        self.reply = reply
    }

    func send(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String
    ) async throws -> (HTTPResponse, HTTPBody?) {
        sent.add(
            Sent(
                method: request.method.rawValue, path: request.path ?? "",
                authorization: request.headerFields[.authorization]))
        switch reply {
        case .failure(let error):
            throw error
        case .text(let status, let text):
            var headers = HTTPFields()
            headers[.contentType] = "application/json"
            let response = HTTPResponse(status: .init(code: status), headerFields: headers)
            return (response, text.isEmpty ? nil : HTTPBody(text))
        }
    }
}
