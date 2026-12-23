import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneStrings
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("Typed text searches an artist's unreleased songs after a pause", .timeLimit(.minutes(1)))
struct UnreleasedTypingTests: UnreleasedListSuite {
    let rig = Rig()
    let artist = Fixture.artist("r1")

    @Test("typing sends the text as q once the person pauses, and the old list stays meanwhile")
    func searchesAfterThePause() async throws {
        let model = try await makeModel()
        await rig.detail.onUnreleased { query in
            .success(found(query.isEmpty ? [Fixture.leak("a"), Fixture.leak("b")] : []))
        }
        await model.load()

        model.edit("  b ")
        try #require(model.view.rows.count == 2)
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        await model.settled()

        #expect(model.view.rows.isEmpty)
        #expect(await unreleasedCalls() == [asked(""), asked("b")])
        #expect(model.view.emptyText == "No matches for “b”.")
    }

    @Test("typed text is sent as q after exactly 250 ms of quiet, not at 249 ms")
    func pauseIsTwoHundredFiftyMilliseconds() async throws {
        let model = try await makeModel()
        await model.load()
        model.edit("lea")
        try await rig.clock.waitForSleepers(1)

        rig.clock.advance(by: 0.249)
        let waitingAt249 = rig.clock.pendingDeadlines.count
        rig.clock.advance(by: 0.001)
        let waitingAt250 = rig.clock.pendingDeadlines.count
        rig.clock.advance(by: 1)
        await model.settled()

        #expect(waitingAt249 == 1)
        #expect(waitingAt250 == 0)
        #expect(await unreleasedCalls() == [asked(""), asked("lea")])
    }

    @Test("typing again before the pause ends sends only the last text")
    func debounces() async throws {
        let model = try await makeModel()
        await model.load()

        model.edit("l")
        try await rig.clock.waitForSleepers(1)
        model.edit("le")
        model.edit("lea")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        await model.settled()

        #expect(await unreleasedCalls() == [asked(""), asked("lea")])
    }

    @Test("a new text shows as loading while it is asked, and the old list stays meanwhile")
    func loadingForANewText() async throws {
        let model = try await makeModel()
        await rig.detail.onUnreleased { query in
            .success(
                found(query.isEmpty ? [Fixture.leak("a"), Fixture.leak("b")] : [Fixture.leak("b")]))
        }
        await model.load()
        try #require(!model.view.isLoading)
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "b", behind: gate)
        model.edit("b")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("b") })
        try #require(model.view.isLoading)
        try #require(model.view.rows.map(\.id) == ["a", "b"])

        await gate.open()
        await model.settled()

        #expect(!model.view.isLoading)
        #expect(model.view.rows.map(\.id) == ["b"])
    }

    @Test("an answer for a text that was replaced is not shown")
    func ignoresStaleAnswers() async throws {
        let model = try await makeModel()
        let gate = Gate()
        await rig.detail.onUnreleased { query in
            .success(found([Fixture.leak(query.isEmpty ? "all" : "match")]))
        }
        await model.load()
        await rig.detail.holdUnreleased(matching: "x", behind: gate, evenIfCancelled: true)

        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("x") })
        model.edit("")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        await model.settled()
        await gate.open()
        await ended { await model.readsEnded() }

        #expect(await unreleasedCalls() == [asked(""), asked("x"), asked("")])
        #expect(model.view.rows.map(\.id) == ["all"])
    }

    @Test("leaving the list while a typed text is asked cancels that read")
    func stopCancelsTheRead() async throws {
        let model = try await makeModel()
        await model.load()
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "x", behind: gate)
        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("x") })

        model.stop()
        await gate.open()
        await ended { await model.refresh() }

        #expect(await cancelledReads() == ["x"])
        model.stop()
    }

    @Test("a new text cancels the read of the text it replaced")
    func newTextCancelsTheOldRead() async throws {
        let model = try await makeModel()
        await model.load()
        let gate = Gate()
        await rig.detail.holdUnreleased(matching: "x", behind: gate)
        model.edit("x")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("x") })

        model.edit("y")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.25)
        try await rig.detail.log.waitForCalls(1, matching: { $0 == asked("y") })
        await gate.open()
        await ended { await model.refresh() }

        #expect(await cancelledReads() == ["x"])
        model.stop()
    }
}
