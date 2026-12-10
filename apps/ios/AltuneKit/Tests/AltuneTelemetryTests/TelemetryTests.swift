import AltuneAuthTesting
import AltuneShared
import AltuneTelemetry
import AltuneTelemetryTesting
import AltuneTestSupport
import Foundation
import Testing

/// The outbox and the session, through `Telemetry`, with a manual clock: nothing here sleeps.
@Suite(.timeLimit(.minutes(1)))
struct TelemetryTests {
    private static let start = TelemetryRig.start

    private typealias Rig = TelemetryRig

    private func entry(_ id: String, owner: String?) -> OutboxEntry {
        TelemetryRig.entry(id, owner: owner)
    }

    // MARK: - Sending

    @Test("an event leaves one second after the first, with its session, id and time")
    func sendsAfterTheDelay() async throws {
        let rig = Rig()
        await rig.record()
        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines == [Self.start.addingTimeInterval(1)])
        rig.clock.advance(by: 1)
        try await rig.sender.log.waitForCalls(1)

        let sent = try #require(await rig.sender.log.calls.first)
        #expect(sent.type == .screenView)
        #expect(sent.eventID == "id-1")
        #expect(sent.clientOccurredAt == "2027-01-15T08:00:00.000Z")
        #expect(rig.sessionID(sent) != nil)
    }

    @Test("a flush sends at once, as the app does when it goes to the background")
    func flushSendsAtOnce() async throws {
        let rig = Rig()
        await rig.record(3)
        await rig.telemetry.flush()
        #expect(await rig.sender.log.calls.count == 3)
        #expect(await rig.store.entries.isEmpty)
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("events leave in batches of five sent together, oldest first")
    func batches() async throws {
        let rig = Rig()
        let gate = Gate()
        let running = Concurrency()
        let inside = CallLog<String>()
        await rig.sender.onSend { event in
            await running.enter()
            await inside.record(event.eventID)
            await gate.pass()
            await running.leave()
            return .success(())
        }
        await rig.record(7)
        let flushing = Task { await rig.telemetry.flush() }
        try await inside.waitForCalls(5)
        await gate.open()
        await flushing.value

        #expect(await running.highest == 5)
        let order = await rig.sender.log.calls.map(\.eventID)
        #expect(Set(order.prefix(5)) == Set((1...5).map { "id-\($0)" }))
        #expect(Set(order.suffix(2)) == ["id-6", "id-7"])
    }

    @Test("a flush during a flush joins it and sends nothing twice")
    func flushJoins() async throws {
        let rig = Rig()
        let gate = Gate()
        await rig.sender.onSend { _ in
            await gate.pass()
            return .success(())
        }
        await rig.record(2)
        let first = Task { await rig.telemetry.flush() }
        try await rig.sender.log.waitForCalls(2)
        let second = Task { await rig.telemetry.flush() }
        await gate.open()
        await first.value
        await second.value
        #expect(await rig.sender.log.calls.count == 2)
    }

    // MARK: - Failures

    @Test("a refused event is dropped and nothing is retried")
    func refusedIsDropped() async throws {
        let rig = Rig()
        await rig.sender.onSend { _ in .failure(.refused(.rejected)) }
        await rig.record()
        await rig.telemetry.flush()
        #expect(await rig.store.entries.isEmpty)
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("a server error keeps the event and retries after a growing wait")
    func serverErrorRetries() async throws {
        let rig = Rig()
        await rig.sender.onSend { _ in .failure(.refused(.server)) }
        await rig.record()
        await rig.telemetry.flush()
        #expect(await rig.store.entries.count == 1)
        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines == [Self.start.addingTimeInterval(1)])

        await rig.telemetry.flush()
        #expect(await rig.sender.log.calls.count == 1, "a flush waits for the retry time")

        await rig.sender.onSend { _ in .failure(.refused(.server)) }
        rig.clock.advance(by: 1)
        try await rig.sender.log.waitForCalls(2)
        await rig.telemetry.flush()
        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines == [Self.start.addingTimeInterval(1 + 2)])

        await rig.sender.onSend { _ in .success(()) }
        rig.clock.advance(by: 2)
        try await rig.sender.log.waitForCalls(3)
        await rig.telemetry.flush()
        #expect(await rig.store.entries.isEmpty)
    }

    @Test("no connection stops the pass after the first batch")
    func offlineStopsThePass() async throws {
        let rig = Rig()
        await rig.sender.onSend { _ in .failure(.offline) }
        await rig.record(7)
        await rig.telemetry.flush()
        #expect(await rig.sender.log.calls.count == 5)
        #expect(await rig.store.entries.count == 7)
    }

    @Test("a session that ended keeps the event for when the person signs in again")
    func unauthorizedIsKept() async throws {
        let rig = Rig()
        await rig.sender.onSend { _ in .failure(.refused(.unauthorized)) }
        await rig.record()
        await rig.telemetry.flush()
        #expect(await rig.store.entries.count == 1)
    }

    @Test("a store that cannot be read or written never stops the sending")
    func brokenStore() async throws {
        let rig = Rig()
        await rig.store.failLoads(with: OutboxStoreError(reason: "no read"))
        await rig.store.failSaves(with: OutboxStoreError(reason: "no write"))
        await rig.record()
        await rig.telemetry.flush()
        #expect(await rig.sender.log.calls.count == 1)
        #expect(rig.log.warnings.contains { $0.contains("could not be read") })
        #expect(rig.log.warnings.contains { $0.contains("could not be saved") })
    }

    // MARK: - The cap and the store

    @Test("the outbox holds fifty events and says when it drops the oldest")
    func cap() async throws {
        let rig = Rig()
        await rig.record(OutboxLimits.maxEntries + 10)
        let kept = await rig.store.entries.map(\.event.eventID)
        #expect(kept == (11...60).map { "id-\($0)" })
        #expect(rig.log.warnings.contains { $0.contains("dropped") })
    }

    @Test("events kept from the last launch are sent, and are not lost to a new one")
    func restores() async throws {
        let rig = Rig(holding: [entry("old-1", owner: nil)])
        await rig.record()
        await rig.telemetry.flush()
        #expect(Set(await rig.sender.log.calls.map(\.eventID)) == ["old-1", "id-1"])
    }

    // MARK: - Who an event belongs to

    @Test("a signed-in user's events are sent, and another user's are dropped")
    func owner() async throws {
        let rig = Rig(holding: [entry("theirs", owner: "u2"), entry("mine", owner: "u1")])
        await rig.telemetry.setOwner("u1")
        #expect(await rig.store.entries.map(\.event.eventID) == ["mine"])
        await rig.record()
        #expect(await rig.store.entries.map(\.owner) == ["u1", "u1"])
        await rig.telemetry.flush()
        #expect(Set(await rig.sender.log.calls.map(\.eventID)) == ["mine", "id-1"])
    }

    @Test("another user's events wait unsent until their owner is known")
    func otherOwnerWaits() async throws {
        let rig = Rig(holding: [entry("theirs", owner: "u2")])
        await rig.telemetry.setOwner(nil)
        await rig.telemetry.flush()
        #expect(await rig.sender.log.calls.isEmpty)
        #expect(await rig.store.entries.count == 1)
    }

    @Test("signing out clears what is waiting, here and in the store, and starts a new session")
    func signOut() async throws {
        let rig = Rig()
        await rig.telemetry.setOwner("u1")
        await rig.record(2)
        let before = try #require(await rig.store.entries.first?.event)
        rig.entropy.setRandom(0.5)  // the clock has not moved, so luck tells the sessions apart
        await rig.telemetry.signOut()
        #expect(await rig.store.entries.isEmpty)
        #expect(rig.clock.pendingDeadlines.isEmpty)

        await rig.record()
        await rig.telemetry.flush()
        let after = try #require(await rig.sender.log.calls.first)
        #expect(await rig.sender.log.calls.count == 1)
        #expect(rig.sessionID(after) != rig.sessionID(before))
    }

    @Test("a session lasts until half an hour passes without an event")
    func sessionRotation() async throws {
        let rig = Rig()
        await rig.sender.onSend { _ in .failure(.refused(.server)) }  // events stay queued
        var ids: [String] = []
        for minutes in [0, 0, 29, 31] {
            rig.clock.advance(by: Double(minutes * 60))
            await rig.record()
            if let last = await rig.store.entries.last, let id = rig.sessionID(last.event) {
                ids.append(id)
            }
        }
        #expect(ids.count == 4)
        #expect(Set(ids.prefix(3)).count == 1)
        #expect(ids[3] != ids[0])
    }

    // MARK: - Errors and events through the outbox

    @Test("a client error is reported with the app version and without a token")
    func clientError() async throws {
        let rig = Rig()
        await rig.telemetry.reportClientError(
            ErrorFacts(message: "boom", stack: "at a"), source: .playback)
        let sent = try #require(await rig.store.entries.first?.event)
        #expect(sent.type == .clientError)
        #expect(sent.payload?["source"] == .string("playback"))
        #expect(sent.payload?["app_version"] == .string("1.2.3"))
        #expect(sent.payload?["session_id"] != nil)
    }

    @Test("a cancelled query is not reported")
    func cancelledQueryIsQuiet() async throws {
        let rig = Rig()
        await rig.telemetry.reportClientError(CancellationError(), source: .query)
        #expect(await rig.store.entries.isEmpty)
    }

    @Test("an operational event's correlation id moves to the top level")
    func correlationID() async throws {
        let rig = Rig()
        await rig.telemetry.record(
            ClientEvent(type: .userAction, payload: ["correlation_id": .string("c-1")]))
        let sent = try #require(await rig.store.entries.first?.event)
        #expect(sent.correlationID == "c-1")
        #expect(sent.payload?["correlation_id"] == nil)
    }

    @Test("nothing is sent after dispose")
    func dispose() async throws {
        let rig = Rig()
        await rig.record()
        await rig.telemetry.dispose()
        await rig.telemetry.flush()
        await rig.record()
        #expect(await rig.sender.log.calls.isEmpty)
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }
}
