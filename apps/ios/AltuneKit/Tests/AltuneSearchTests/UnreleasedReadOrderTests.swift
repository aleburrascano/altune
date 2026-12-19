import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

private final class Answers: @unchecked Sendable {
    private let lock = NSLock()
    private var answers: [Result<UnreleasedList, RequestFailure>]

    init(_ answers: [Result<UnreleasedList, RequestFailure>]) {
        self.answers = answers
    }

    func next() -> Result<UnreleasedList, RequestFailure> {
        lock.withLock { answers.count > 1 ? answers.removeFirst() : answers[0] }
    }
}

private func leak(_ id: String) -> UnreleasedHit {
    UnreleasedHit(identityKey: IdentityKey(id), title: "Leak \(id)")
}

@MainActor
@Suite(
    "An artist's unreleased list shows the answer to the newest read", .timeLimit(.minutes(1)))
struct UnreleasedReadOrderTests {
    let rig = Rig()

    private func unreleasedCalls() async -> Int {
        await rig.detail.log.count(matching: {
            if case .artistUnreleased = $0 { return true }
            return false
        })
    }

    @Test(
        "a look while pending that answers first wins over an older read that answers or fails last",
        arguments: [
            Result<UnreleasedList, RequestFailure>.success(
                UnreleasedList(items: [leak("a")], isPending: true)),
            .failure(.timedOut),
        ])
    func newestReadWins(older: Result<UnreleasedList, RequestFailure>) async throws {
        let artist = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        let model = rig.feature.makeUnreleasedList(try #require(DetailTarget(hit: artist)))
        await rig.detail.set(
            unreleased: .success(UnreleasedList(items: [leak("a")], isPending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)
        let newest = UnreleasedList(items: [leak("a"), leak("b")], isPending: false)
        let answers = Answers([.success(newest), older])
        await rig.detail.onUnreleased { _ in answers.next() }
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        let checking = Task { await model.checkAgain() }
        try await rig.detail.log.waitForCalls(
            2,
            matching: {
                if case .artistUnreleased = $0 { return true }
                return false
            })
        await rig.detail.holdUnreleased(matching: "no hold", behind: Gate())
        rig.clock.advance(by: UnreleasedQuery.pendingPollSeconds)
        try await eventually { model.list == newest }
        await gate.open()
        await checking.value
        model.stop()

        #expect(await unreleasedCalls() == 3)
        #expect(model.list == newest)
        #expect(model.failure == nil)
    }
}
