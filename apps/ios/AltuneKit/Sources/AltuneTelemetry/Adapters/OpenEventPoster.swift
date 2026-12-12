import Foundation
import HTTPTypes
import OpenAPIRuntime

struct OpenEventPoster: Sendable {
    static let path = "/v1/public/telemetry/events"

    private static let platformHeader = headerName("X-Altune-Platform")
    private static let appVersionHeader = headerName("X-Altune-App-Version")

    let transport: any ClientTransport
    let serverURL: URL
    let appVersion: String

    private static func headerName(_ text: String) -> HTTPField.Name {
        guard let name = HTTPField.Name(text) else {
            preconditionFailure("\(text) is a valid HTTP field name")
        }
        return name
    }

    func post(_ event: WireEvent) async throws(SendFailure) {
        do {
            var request = HTTPRequest(method: .post, scheme: nil, authority: nil, path: Self.path)
            request.headerFields[.contentType] = "application/json"
            request.headerFields[Self.platformHeader] = "ios"
            request.headerFields[Self.appVersionHeader] = appVersion
            let body = HTTPBody(try JSONEncoder().encode(event))
            let (response, _) = try await transport.send(
                request, body: body, baseURL: serverURL, operationID: "postV1PublicTelemetryEvents"
            )
            guard (200..<300).contains(response.status.code) else {
                throw SendFailure.api(status: response.status.code)
            }
        } catch let failure as SendFailure {
            throw failure
        } catch is URLError {
            throw SendFailure.network
        } catch {
            throw SendFailure.other
        }
    }
}
