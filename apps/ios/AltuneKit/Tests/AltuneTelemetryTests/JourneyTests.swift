import AltuneShared
import AltuneTelemetry
import Foundation
import Testing

private final class SteppedClock: MonotonicClock, @unchecked Sendable {
    var now = 1_000

    func nowMs() -> Int { now }
}

@Suite(.timeLimit(.minutes(1)))
struct JourneyTests {
    private func env(_ clock: SteppedClock) -> JourneyEnv {
        JourneyEnv(clock: clock, newCorrelationID: { "journey-1" })
    }

    @Test("a journey carries one correlation id and measures elapsed_ms on the injected clock")
    func elapsedAndID() throws {
        let clock = SteppedClock()
        let started = ClientEvent.beginSigninSubmitted(env: env(clock))
        clock.now += 250
        let ended = try #require(
            ClientEvent.endSessionEstablished(
                journey: started.journey, tokenRequestMs: 80))
        #expect(started.event.correlationID == "journey-1")
        #expect(ended.type == .sessionEstablished)
        #expect(ended.correlationID == "journey-1")
        #expect(ended.payload == ["token_request_ms": .int(80), "elapsed_ms": .int(250)])
    }

    @Test("a journey ends once, and a second end sends nothing")
    func endsOnce() {
        let started = ClientEvent.beginSigninSubmitted(env: env(SteppedClock()))
        #expect(ClientEvent.endSessionEstablished(journey: started.journey) != nil)
        #expect(ClientEvent.endSessionEstablished(journey: started.journey) == nil)
    }

    @Test("elapsed_ms is never negative when the clock steps back")
    func steppedBack() throws {
        let clock = SteppedClock()
        let started = ClientEvent.beginSigninSubmitted(env: env(clock))
        clock.now -= 500
        let ended = try #require(ClientEvent.endSessionEstablished(journey: started.journey))
        #expect(ended.payload == ["elapsed_ms": .int(0)])
    }

    @Test("a journey that continues keeps the correlation id and measures from its own start")
    func continuation() throws {
        let clock = SteppedClock()
        let first = ClientEvent.beginPlayRequested(env: env(clock))
        clock.now += 400
        let audible = try #require(ClientEvent.endAudioAudible(journey: first.journey))
        let next = ClientEvent.beginAudioAudible(env: env(clock).continuing(first.journey))
        clock.now += 100
        let left = try #require(ClientEvent.endTrackLeft(journey: next.journey))
        #expect(audible.payload?["elapsed_ms"] == .int(400))
        #expect(next.event.correlationID == first.event.correlationID)
        #expect(left.correlationID == first.journey.correlationID)
        #expect(left.payload?["elapsed_ms"] == .int(100))
    }

    @Test("a timed step is measured on the injected clock and sent with the end event")
    func timedStep() throws {
        let clock = SteppedClock()
        let started = ClientEvent.beginSigninSubmitted(env: env(clock))
        let answer = started.journey.timed(.validateFormMs) {
            clock.now += 30
            return "valid"
        }
        clock.now += 45
        let ended = try #require(ClientEvent.endSessionEstablished(journey: started.journey))
        #expect(answer == "valid")
        #expect(ended.payload == ["validate_form_ms": .int(30), "elapsed_ms": .int(75)])
    }

    @Test("an async step is timed until it returns, and a step that throws is still recorded")
    func asyncAndThrowingSteps() async throws {
        struct StorageFull: Error {}
        let clock = SteppedClock()
        let started = ClientEvent.beginSigninSubmitted(env: env(clock))
        await started.journey.timed(.tokenRequestMs) {
            await Task.yield()
            clock.now += 30
        }
        #expect(throws: StorageFull.self) {
            try started.journey.timed(.persistSessionMs) {
                clock.now += 45
                throw StorageFull()
            }
        }
        let ended = try #require(ClientEvent.endSessionEstablished(journey: started.journey))
        #expect(ended.payload?["token_request_ms"] == .int(30))
        #expect(ended.payload?["persist_session_ms"] == .int(45))
    }

    @Test("a field the caller names wins over a timed step, and a step is capped at its limit")
    func explicitAndCappedSteps() throws {
        let clock = SteppedClock()
        let started = ClientEvent.beginSigninSubmitted(env: env(clock))
        started.journey.timed(.validateFormMs) { clock.now += 90_000_000 }
        started.journey.timed(.routeToLibraryMs) { clock.now += 30 }
        let ended = try #require(
            ClientEvent.endSessionEstablished(journey: started.journey, routeToLibraryMs: 7))
        #expect(ended.payload?["validate_form_ms"] == .int(86_400_000))
        #expect(ended.payload?["route_to_library_ms"] == .int(7))
    }

    @Test("the calls a journey scopes carry its correlation id")
    func scopedCalls() async {
        let started = ClientEvent.beginSigninSubmitted(env: env(SteppedClock()))
        let seen = await started.journey.scope { CorrelationScope.current }
        #expect(seen == "journey-1")
        #expect(CorrelationScope.current == nil)
    }

    @Test("the session marker says which events go without a session")
    func sessionMarker() {
        #expect(EventType.signinSubmitted.session(payload: nil) == .anonymous)
        #expect(EventType.screenView.session(payload: nil) == .required)
        #expect(EventType.appUsable.session(payload: nil) == .either)
        #expect(EventType.failureShown.session(payload: ["area": .string("signin")]) == .anonymous)
        #expect(EventType.failureShown.session(payload: ["area": .string("download")]) == .required)
        #expect(EventType.failureShown.session(payload: nil) == .required)
    }

    @Test("a field passed as nil is sent as null and a field left out is not sent")
    func nullAndOmitted() {
        let unknown: EventProviderID? = nil
        let sent = ClientEvent.buildLibraryAdd(provider: unknown)
        #expect(sent.payload == ["provider": .null])
        #expect(ClientEvent.buildLibraryAdd().payload == nil)
    }

    @Test("an id with a character the server would refuse is not made")
    func idRefused() {
        #expect(EventTrackID("a b") == nil)
        #expect(EventTrackID("abc-1")?.value == "abc-1")
    }
}
