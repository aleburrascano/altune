import AltuneSearch
import AltuneShared
import Testing

@Suite("A failed add is sorted into what the add event reports", .timeLimit(.minutes(1)))
struct AddFailureTests {
    @Test(
        "each request failure becomes network, rejected, cancelled or server",
        arguments: [
            (RequestFailure.offline, AddFailure.network),
            (.timedOut, .network),
            (.refused(.timeout), .network),
            (.refused(.rejected), .rejected),
            (.refused(.conflict), .rejected),
            (.refused(.rateLimited), .rejected),
            (.cancelled, .cancelled),
            (.refused(.server), .server),
            (.refused(.unauthorized), .server),
            (.refused(.notFound), .server),
            (.refused(.unknown), .server),
            (.unreadableReply, .server),
        ])
    func sorted(failure: RequestFailure, expected: AddFailure) {
        #expect(AddFailure(failure) == expected)
    }
}
