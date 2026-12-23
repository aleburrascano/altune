import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneStrings
import AltuneTestSupport
import Foundation
import Testing

private final class NumberedAnswers: @unchecked Sendable {
    private let lock = NSLock()
    private var asked = 0

    func next() -> Result<UnreleasedList, RequestFailure> {
        let number = lock.withLock {
            asked += 1
            return asked
        }
        let leak = UnreleasedHit(identityKey: IdentityKey("\(number)"), title: "Leak \(number)")
        return .success(UnreleasedList(items: [leak], outcome: .pending))
    }
}

@MainActor
@Suite("A pending unreleased list is followed for 3 minutes", .timeLimit(.minutes(1)))
struct UnreleasedPendingTests: UnreleasedListSuite {
    let rig = Rig()
    let artist = Fixture.artist("r1")

    @Test("a look again at a pending list of the same text does not show as loading")
    func pendingLookIsNotLoading() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a")], pending: true)))
        await model.load()
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 10)
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })

        #expect(!model.view.isLoading)
        #expect(model.view.rows.map(\.id) == ["a"])
        await gate.open()
        model.stop()
    }

    @Test("check again shows as loading while it is asked")
    func checkAgainShowsWorking() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a")], pending: true)))
        await model.load()
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "", behind: gate)

        let checking = Task { await model.checkAgain() }
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })
        try #require(model.view.isLoading)

        await gate.open()
        await checking.finished()

        #expect(!model.view.isLoading)
        model.stop()
    }

    @Test("a list that is still pending is asked again every 10 seconds, until it is not pending")
    func pollsWhilePending() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a")], pending: true)))
        await model.load()
        try #require(model.view.isStillFinding)
        try await rig.clock.waitForSleepers(1)
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a"), Fixture.leak("b")])))

        rig.clock.advance(by: 10)
        try await eventually { model.view.rows.count == 2 }

        #expect(!model.view.isStillFinding)
        #expect(!model.view.isBudgetSpent)
        #expect(await unreleasedCalls() == [asked(""), asked("")])
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("a pending list is asked again after exactly 10 seconds, not at 9.999")
    func pendingPollIsTenSeconds() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a")], pending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)

        rig.clock.advance(by: 9.999)
        let waitingAt9999 = rig.clock.pendingDeadlines.count
        let askedAt9999 = await unreleasedCalls()
        rig.clock.advance(by: 0.001)
        let waitingAt10 = rig.clock.pendingDeadlines.count
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })
        model.stop()

        #expect(waitingAt9999 == 1)
        #expect(askedAt9999 == [asked("")])
        #expect(waitingAt10 == 0)
        #expect(await unreleasedCalls() == [asked(""), asked("")])
    }

    @Test("after 3 minutes of pending the person can check again, which starts the 3 minutes over")
    func pollBudget() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([], pending: true)))
        await model.load()

        for round in 1...18 {
            try await rig.clock.waitForSleepers(1)
            rig.clock.advance(by: 10)
            try await rig.detail.log.waitForCalls(round + 1, matching: { $0 == asked("") })
        }
        await ended { await model.readsEnded() }
        try #require(model.view.isBudgetSpent)
        try #require(!model.view.isStillFinding)
        try #require(rig.clock.pendingDeadlines.isEmpty)
        try #require(await unreleasedCalls().count == 19)

        await model.checkAgain()

        #expect(!model.view.isBudgetSpent)
        #expect(model.view.isStillFinding)
        model.stop()
    }

    @Test("a load while a pending list waits to be asked again keeps the wait it had")
    func loadKeepsThePendingWait() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a")], pending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)

        rig.clock.advance(by: 5)
        await ended { await model.load() }
        try await rig.clock.waitForSleepers(1)
        try #require(rig.clock.pendingDeadlines == [Rig.start.addingTimeInterval(10)])
        rig.clock.advance(by: 5)

        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })
        model.stop()
    }

    @Test("a refresh that shows a pending list waits a full 10 seconds before it looks again")
    func refreshStartsTheWaitOver() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a")], pending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)

        rig.clock.advance(by: 4)
        await model.refresh()
        try await rig.clock.waitForSleepers(1)

        #expect(rig.clock.pendingDeadlines == [Rig.start.addingTimeInterval(14)])
        #expect(await unreleasedCalls() == [asked(""), asked("")])
        model.stop()
    }

    @Test("leaving the list puts away the wait to look again and the wait for typed text")
    func stopEndsTheWaits() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a")], pending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)
        model.edit("lea")
        try await rig.clock.waitForSleepers(2)

        model.stop()

        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("a new text puts away the wait to look again at the pending list it replaced")
    func newTextEndsThePendingWait() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a")], pending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "x", behind: gate)

        model.edit("x")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("x") })

        #expect(rig.clock.pendingDeadlines.isEmpty)
        await gate.open()
        model.stop()
    }

    @Test("a new text's pending list gets its own 3 minutes, after the old text's ran out")
    func newTextStartsTheBudgetOver() async throws {
        let model = try await makeModel()
        await rig.detail.onUnreleased { query in
            .success(found([Fixture.leak(query.isEmpty ? "a" : "x")], pending: true))
        }
        await model.load()
        for round in 1...18 {
            try await rig.clock.waitForSleepers(1)
            rig.clock.advance(by: 10)
            try await rig.detail.log.waitForCalls(round + 1, matching: { $0 == asked("") })
        }
        try await eventually { model.view.isBudgetSpent }

        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await eventually { model.view.rows.map(\.id) == ["x"] }

        #expect(model.view.isStillFinding)
        #expect(!model.view.isBudgetSpent)
        model.stop()
    }

    @Test("a refresh while a pending list waits to look again does not use up one of its 18 looks")
    func refreshKeepsTheLooks() async throws {
        let model = try await makeModel()
        let answers = NumberedAnswers()
        await rig.detail.onUnreleasedAsked { _ in answers.next() }
        await model.load()
        try await rig.clock.waitForSleepers(1)
        await model.refresh()

        for look in 1...17 {
            try await rig.clock.waitForSleepers(1)
            rig.clock.advance(by: 10)
            let shown = IdentityKey("\(look + 2)")
            try await eventually { model.view.rows.map(\.id) == [shown] }
        }

        #expect(model.view.isStillFinding)
        #expect(!model.view.isBudgetSpent)
        model.stop()
    }

    @Test("a pending list whose look again failed is followed again on the next load")
    func loadAfterAFailedLookFollowsAgain() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a")], pending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)
        await rig.detail.set(unreleased: .failure(.offline))
        rig.clock.advance(by: 10)
        try await rig.detail.log.waitForCalls(2, matching: { $0 == asked("") })
        await ended { await model.readsEnded() }
        try #require(model.view.failure != nil)
        await rig.detail.set(unreleased: .success(found([Fixture.leak("b")], pending: true)))

        await model.load()
        try? await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 10)
        try? await rig.detail.log.waitForCalls(3, matching: { $0 == asked("") })
        model.stop()

        #expect(await unreleasedCalls() == [asked(""), asked(""), asked("")])
    }

    @Test("a pending unreleased list left and returned to is followed again")
    func unreleasedPollsOnReturn() async throws {
        let model = try await makeModel()
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a")], pending: true)))
        await model.load()
        try await rig.clock.waitForSleepers(1)

        model.stop()
        await model.load()
        try await rig.clock.waitForSleepers(1)
        await rig.detail.set(unreleased: .success(found([Fixture.leak("a"), Fixture.leak("b")])))
        rig.clock.advance(by: 10)
        try await eventually { model.view.rows.count == 2 }
        model.stop()

        #expect(!model.view.isStillFinding)
    }
}
