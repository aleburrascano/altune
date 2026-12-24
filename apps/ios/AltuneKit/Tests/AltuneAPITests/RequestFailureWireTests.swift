import AltuneAPI
import AltuneShared
import Foundation
import OpenAPIRuntime
import Testing

@Suite("A failed call becomes the failure a screen can word", .timeLimit(.minutes(1)))
struct RequestFailureWireTests {
    @Test(
        "a status the server refuses with is a refusal of its kind, and a gateway timeout timed out",
        arguments: [
            (503, RequestFailure.refused(.server)),
            (504, .timedOut),
        ]
    )
    func refusal(status: Int, failure: RequestFailure) {
        #expect(RequestFailure(from: RefusedByServer(status: status)) == failure)
    }

    @Test(
        "a connection that fails is worded by what went wrong",
        arguments: [
            (URLError(.timedOut), RequestFailure.timedOut),
            (URLError(.notConnectedToInternet), .offline),
            (URLError(.networkConnectionLost), .offline),
            (URLError(.cannotFindHost), .offline),
            (URLError(.cancelled), .cancelled),
        ]
    )
    func connection(error: URLError, failure: RequestFailure) {
        #expect(RequestFailure(from: error) == failure)
    }

    @Test("a cancelled task is a cancelled call, not a failure to show")
    func taskCancelled() {
        #expect(RequestFailure(from: CancellationError()) == .cancelled)
    }

    @Test("a client error is worded by the error it wraps")
    func clientError() {
        let wrapped = ClientError(
            operationID: "getV1Search", operationInput: "", causeDescription: "refused",
            underlyingError: RefusedByServer(status: 504))

        #expect(RequestFailure(from: wrapped) == .timedOut)
    }

    @Test("any other error is a reply the app cannot read")
    func unreadable() {
        let unreadable = DecodingError.dataCorrupted(
            DecodingError.Context(codingPath: [], debugDescription: "not a page"))

        #expect(RequestFailure(from: unreadable) == .unreadableReply)
    }
}
