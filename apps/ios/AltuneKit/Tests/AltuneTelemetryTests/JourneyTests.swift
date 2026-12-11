import AltuneTelemetry
import Foundation
import Testing

private final class SteppedClock: JourneyClock, @unchecked Sendable {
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
