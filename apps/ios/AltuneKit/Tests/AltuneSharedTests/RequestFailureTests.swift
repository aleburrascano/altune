import AltuneShared
import Testing

@Suite(.timeLimit(.minutes(1)))
struct RequestFailureTests {
    @Test(
        "every kind of failure has its own reason, with no status code in it",
        arguments: [
            (RequestFailure.offline, "You seem to be offline."),
            (.timedOut, "The server took too long to answer."),
            (.unreadableReply, "Altune sent a reply this app can't read."),
            (.cancelled, "The request was cancelled."),
            (.refused(.unauthorized), "Your session has ended. Sign in again."),
            (.refused(.notFound), "It could not be found."),
            (.refused(.timeout), "The server took too long to answer."),
            (.refused(.rateLimited), "Too many requests. Wait a moment."),
            (.refused(.conflict), "That is not allowed right now."),
            (.refused(.server), "The server had a problem."),
            (.refused(.rejected), "Something went wrong."),
            (.refused(.unknown), "Something went wrong."),
        ]
    )
    func failureWords(failure: RequestFailure, reason: String) {
        #expect(failure.reason == reason)
        #expect(!failure.reason.contains("500"))
    }

    @Test("a thing that is already gone is told apart from other refusals")
    func gone() {
        #expect(RequestFailure.refused(.notFound).isGone)
        #expect(!RequestFailure.refused(.server).isGone)
        #expect(!RequestFailure.offline.isGone)
    }

    @Test("a load carries its value or its failure, and maps only a value")
    func load() {
        let loaded: Load<Int> = .loaded(2)
        #expect(loaded.value == 2)
        #expect(loaded.map { $0 * 2 } == .loaded(4))
        #expect(Load<Int>.failed(.offline).map { $0 * 2 } == .failed(.offline))
        #expect(Load<Int>.loading.value == nil)
    }
}
