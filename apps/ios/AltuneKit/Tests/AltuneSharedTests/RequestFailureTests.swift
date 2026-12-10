import AltuneShared
import Testing

@Suite(.timeLimit(.minutes(1)))
struct RequestFailureTests {
    @Test(
        "every kind of failure has words that say what to do next",
        arguments: [
            RequestFailure.offline, .timedOut, .unreadableReply, .cancelled,
            .refused(.unauthorized), .refused(.notFound), .refused(.timeout),
            .refused(.rateLimited), .refused(.conflict), .refused(.server),
            .refused(.rejected), .refused(.unknown),
        ]
    )
    func failureWords(failure: RequestFailure) {
        let text = failure.message(whileTrying: "search")

        #expect(text.hasPrefix("Couldn't search. "))
        #expect(text.hasSuffix(" Try again."))
        #expect(!text.contains("500"))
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
