import AltunePlaybackTesting
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct EngineContractTests {
    @Test("the fake engine keeps the contract every engine keeps")
    func fakeKeepsTheContract() throws {
        try PlayerEngineContract.verify { FakePlayerEngine() }
    }
}
