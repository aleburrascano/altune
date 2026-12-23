import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("A typed search commits once the person pauses", .timeLimit(.minutes(1)))
struct SearchTypingTests: SearchModelSuite {
    let rig = Rig()

    @Test("typing commits once, after the pause, and does not put the search in the history")
    func typingCommitsAfterThePause() async throws {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])

        model.edit("da")
        model.edit("daf")
        model.edit("daft")
        try await rig.clock.waitForSleepers(2)
        try #require(model.results == nil)
        rig.clock.advance(by: 0.3)
        await model.settled()

        #expect(await searches() == [firstPage("daft")])
        #expect(model.results?.plainResults == [Fixture.track("t1")])
        #expect(await !rig.search.log.calls.contains(.record("daft")))
    }

    @Test("typing commits after exactly 300 ms of quiet, not at 299 ms")
    func pauseIsThreeHundredMilliseconds() async throws {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])
        model.edit("daft")
        try await rig.clock.waitForSleepers(2)

        rig.clock.advance(by: 0.299)
        let waitingAt299 = rig.clock.pendingDeadlines.count
        let resultsAt299 = model.results
        rig.clock.advance(by: 0.001)
        let waitingAt300 = rig.clock.pendingDeadlines.count
        rig.clock.advance(by: 1)
        await model.settled()

        #expect(waitingAt299 == 1)
        #expect(resultsAt299 == nil)
        #expect(waitingAt300 == 0)
        #expect(await searches() == [firstPage("daft")])
    }

    @Test("typed text is not rewritten while the person types")
    func typedTextIsKept() async throws {
        let model = rig.searchModel()
        await answer(with: [])

        model.edit("daft   punk ")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: 0.3)
        await model.settled()

        #expect(model.text == "daft   punk ")
        #expect(await searches() == [firstPage("daft punk")])
    }

    @Test("one character is too short: the person is told and nothing is sent")
    func tooShort() async throws {
        let model = rig.searchModel()

        model.edit("d")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.3)
        await model.settled()

        #expect(model.hint == "Type at least 2 characters to search.")
        #expect(model.results == nil)
        #expect(await rig.search.log.calls.isEmpty)
    }

    @Test("emptying the box clears the results")
    func emptyingClears() async throws {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])
        await model.submit("daft")

        model.edit("")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.3)
        await model.settled()

        #expect(model.results == nil)
        #expect(model.hint == nil)
    }

    @Test("a key typed during the pause starts the 300 ms again, so only the newest pause waits")
    func keyRestartsThePause() async throws {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])

        model.edit("da")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: 0.2)
        model.edit("daft")
        try await rig.clock.waitForSleepers(2)
        let waiting = rig.clock.pendingDeadlines.map {
            ($0.timeIntervalSince(Rig.start) * 1_000).rounded()
        }
        rig.clock.advance(by: 0.3)
        try await rig.search.log.waitForCalls(1, matching: { $0.isSearch })

        #expect(waiting == [320, 500])
        #expect(await searches() == [firstPage("daft")])
    }
}
