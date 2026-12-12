import AltuneOffline
import AltunePlayerWiring
import AltuneShared
import AltuneTelemetry
import Foundation
import Testing

private struct FrozenClock: MonotonicClock {
    func nowMs() -> Int { 1_000 }
}

private final class Collected: @unchecked Sendable {
    private let lock = NSLock()
    private var stored: [ClientEvent] = []

    var events: [ClientEvent] {
        lock.withLock { stored }
    }

    func add(_ event: ClientEvent) {
        lock.withLock { stored.append(event) }
    }
}

private final class Counter: @unchecked Sendable {
    private let lock = NSLock()
    private var count = 0

    func next() -> String {
        lock.withLock {
            count += 1
            return "j\(count)"
        }
    }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct OfflineEventsTests {
    private var env: JourneyEnv {
        JourneyEnv(clock: FrozenClock(), newCorrelationID: { "j1" })
    }

    private func recorder(_ sent: Collected) -> TelemetryRecorder {
        let counter = Counter()
        return TelemetryRecorder(
            journeys: JourneyEnv(clock: FrozenClock(), newCorrelationID: { counter.next() }),
            send: { sent.add($0) })
    }

    @Test("[offline-saves.save] one song, up to 50 and over 50 are told apart on the request")
    func saveSizes() {
        #expect(OfflineEvents.saveSize(forCount: 0) == .song)
        #expect(OfflineEvents.saveSize(forCount: 1) == .song)
        #expect(OfflineEvents.saveSize(forCount: 2) == .playlistUpTo50)
        #expect(OfflineEvents.saveSize(forCount: 50) == .playlistUpTo50)
        #expect(OfflineEvents.saveSize(forCount: 51) == .playlistOver50)

        let started = ClientEvent.beginSaveRequested(
            env: env, saveSize: OfflineEvents.saveSize(forCount: 60))
        #expect(started.event.type == .saveRequested)
        #expect(started.event.payload?["save_size"] == .string("playlist_over_50"))
    }

    @Test("[offline-saves.save] a song is saved: requested, queued, then ready and finished once")
    func songSaved() {
        let sent = Collected()
        let journeys = OfflineJourneys(recorder: recorder(sent))

        journeys.requested(["t1"], count: 1, savedBytes: 10, freeBytes: 500)
        #expect(sent.events.map(\.type) == [.saveRequested, .saveStateShown])
        #expect(sent.events[1].payload?["state"] == .string("queued"))
        #expect(sent.events[1].payload?["refused_up_front"] == .bool(false))
        #expect(sent.events[1].payload?["saved_bytes"] == .int(10))
        #expect(sent.events[1].payload?["free_bytes"] == .int(500))

        let done = SaveSettlement(trackID: "t1", attempts: 2, failure: nil, bytes: 7)
        journeys.settled(done)
        journeys.settled(done)

        #expect(sent.events.map(\.type).suffix(2) == [.saveReady, .saveFinished])
        #expect(sent.events[3].payload?["ready"] == .bool(true))
        #expect(sent.events[3].payload?["attempts"] == .int(2))
        #expect(sent.events[3].payload?["first_attempt_failed"] == .bool(true))
        #expect(sent.events[3].payload?["file_size"] == .int(7))
        #expect(sent.events[3].payload?["failure_cause"] == nil)
        #expect(Set(sent.events.map(\.correlationID)).count == 1)
    }

    @Test("[offline-saves.save] a song that failed ends as finished with its cause and no ready")
    func songFailed() {
        let sent = Collected()
        let journeys = OfflineJourneys(recorder: recorder(sent))
        journeys.requested(["t1"], count: 1, savedBytes: 0, freeBytes: nil)

        journeys.settled(
            SaveSettlement(trackID: "t1", attempts: 3, failure: .expiredLink, bytes: 0))

        #expect(sent.events.map(\.type) == [.saveRequested, .saveStateShown, .saveFinished])
        #expect(sent.events[2].payload?["ready"] == .bool(false))
        #expect(sent.events[2].payload?["failure_cause"] == .string("signed_url"))
        #expect(sent.events[1].payload?["free_bytes"] == nil)
    }

    @Test("[offline-saves.save] a cancelled song sends nothing more")
    func songCancelled() {
        let sent = Collected()
        let journeys = OfflineJourneys(recorder: recorder(sent))
        journeys.requested(["t1"], count: 1, savedBytes: 0, freeBytes: nil)

        journeys.settled(
            SaveSettlement(trackID: "t1", attempts: 1, failure: .cancelled, bytes: 0))

        #expect(sent.events.count == 2)
    }

    @Test("[offline-saves.save] a playlist sends one request per song, each ending alone")
    func playlistSaved() {
        let sent = Collected()
        let journeys = OfflineJourneys(recorder: recorder(sent))

        journeys.requested(["a", "b"], count: 2, savedBytes: 0, freeBytes: nil)
        journeys.settled(SaveSettlement(trackID: "b", attempts: 1, failure: nil, bytes: 1))

        let types = sent.events.map(\.type)
        #expect(types.filter { $0 == .saveRequested }.count == 2)
        #expect(types.suffix(2) == [.saveReady, .saveFinished])
        #expect(
            sent.events[0].payload?["save_size"] == .string("playlist_up_to_50"))
        #expect(sent.events.last?.correlationID != sent.events[0].correlationID)
    }

    @Test("[offline-saves.save] a refused save ends as refused up front")
    func refused() {
        let sent = Collected()
        let journeys = OfflineJourneys(recorder: recorder(sent))

        journeys.refused(count: 1, savedBytes: 9, freeBytes: 3)

        #expect(sent.events.map(\.type) == [.saveRequested, .saveStateShown])
        #expect(sent.events[1].payload?["state"] == .string("refused"))
        #expect(sent.events[1].payload?["refused_up_front"] == .bool(true))
    }

    @Test("failures of a save and of a check are told apart for the wire")
    func causes() {
        #expect(OfflineEvents.failureCause(.network) == .network)
        #expect(OfflineEvents.failureCause(.timedOut) == .network)
        #expect(OfflineEvents.failureCause(.expiredLink) == .signedUrl)
        #expect(OfflineEvents.failureCause(.storageFull) == .storageFull)
        #expect(OfflineEvents.failureCause(.disk) == .storageFull)
        #expect(OfflineEvents.failureCause(.notFound) == .notAcquiredYet)
        #expect(OfflineEvents.failureCause(.server) == .other)
    }

    @Test("[offline-downloads.remove-all.confirm] storage shown is sent once per showing")
    func storageShown() {
        let sent = Collected()
        let journeys = OfflineJourneys(recorder: recorder(sent))

        journeys.storageShown()

        #expect(sent.events.map(\.type) == [.storageShown])
    }

    @Test("a song that was removed settles with nothing")
    func dropped() {
        let sent = Collected()
        let journeys = OfflineJourneys(recorder: recorder(sent))
        journeys.requested(["t1"], count: 1, savedBytes: 0, freeBytes: nil)
        journeys.dropped("t1")
        journeys.settled(SaveSettlement(trackID: "t1", attempts: 1, failure: nil, bytes: 1))

        #expect(sent.events.count == 2)
    }

    @Test("[offline-saves.save] a save of more than 64 songs still ends the first song")
    func largePlaylist() {
        let sent = Collected()
        let journeys = OfflineJourneys(recorder: recorder(sent))
        let ids = (0..<120).map { "t\($0)" }
        journeys.requested(ids, count: ids.count, savedBytes: 0, freeBytes: nil)

        journeys.settled(SaveSettlement(trackID: "t0", attempts: 1, failure: nil, bytes: 1))
        journeys.settled(SaveSettlement(trackID: "t119", attempts: 1, failure: nil, bytes: 1))

        let types = sent.events.map(\.type)
        #expect(types.filter { $0 == .saveReady }.count == 2)
        #expect(types.filter { $0 == .saveFinished }.count == 2)
    }

    @Test("the saved check ends the app-open journey as saved_verified, once")
    func savedVerified() throws {
        let opened = ClientEvent.beginAppOpened(env: env)

        let ended = try #require(
            OfflineEvents.savedVerified(
                opened.journey, intact: false, failure: .fileMissing, errorPct: 25))

        #expect(ended.type == .savedVerified)
        #expect(ended.payload?["intact"] == .bool(false))
        #expect(ended.payload?["failure_cause"] == .string("file_missing"))
        #expect(ended.payload?["error_pct"] == .number(25))
        #expect(
            OfflineEvents.savedVerified(opened.journey, intact: true, failure: nil, errorPct: 0)
                == nil)
    }

    @Test("an intact saved check leaves failure_cause out")
    func savedVerifiedIntact() throws {
        let opened = ClientEvent.beginAppOpened(env: env)

        let ended = try #require(
            OfflineEvents.savedVerified(opened.journey, intact: true, failure: nil, errorPct: 0))

        #expect(ended.payload?["intact"] == .bool(true))
        #expect(ended.payload?["failure_cause"] == nil)
    }

    @Test("the saved list ends the app-open journey as saved_list_shown with its timings")
    func savedListShown() throws {
        let opened = ClientEvent.beginAppOpened(env: env)

        let ended = try #require(
            OfflineEvents.savedListShown(opened.journey, indexLoadMs: 12, fileCheckMs: 30))

        #expect(ended.type == .savedListShown)
        #expect(ended.payload?["index_load_ms"] == .int(12))
        #expect(ended.payload?["file_check_ms"] == .int(30))
        #expect(OfflineEvents.savedListShown(opened.journey, indexLoadMs: 1, fileCheckMs: 1) == nil)
    }

    @Test("[offline-downloads.track.remove] a removal reports what went and what stayed, once")
    func removeFinished() throws {
        let started = ClientEvent.beginRemoveRequested(env: env)

        let ended = try #require(
            OfflineEvents.removeFinished(started.journey, requested: 5, failed: 2))

        #expect(started.event.type == .removeRequested)
        #expect(ended.type == .removeFinished)
        #expect(ended.payload?["requested"] == .int(5))
        #expect(ended.payload?["removed"] == .int(3))
        #expect(ended.payload?["left_behind"] == .int(2))
        #expect(OfflineEvents.removeFinished(started.journey, requested: 5, failed: 2) == nil)
    }
}
