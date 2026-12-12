import AltuneTelemetry
import AltuneTelemetryTesting
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct TelemetryOpenEventTests {
    private typealias Rig = TelemetryRig

    @Test("an event with no session is open: it has no owner, no session id and survives sign out")
    func openEvents() async throws {
        let rig = Rig()
        let started = await rig.telemetry.begin { ClientEvent.beginSigninSubmitted(env: $0) }
        await rig.telemetry.setOwner("u1")
        await rig.record()
        let held = await rig.store.entries
        #expect(held.map(\.open) == [true, false])
        #expect(held.map(\.owner) == [nil, "u1"])
        #expect(rig.sessionID(held[0].event) == nil)
        #expect(held[0].event.correlationID == started.correlationID)
        #expect(rig.sessionID(held[1].event) != nil)

        await rig.telemetry.signOut()
        #expect(await rig.store.entries.map(\.open) == [true])

        await rig.telemetry.flush()
        #expect(await rig.sender.openIDs.calls == [held[0].event.eventID])
        #expect(await rig.store.entries.isEmpty)
    }

    @Test("an event that may go either way is open until someone is signed in")
    func eitherWay() async throws {
        let rig = Rig()
        await rig.telemetry.record(
            ClientEvent.beginProcessStarted(env: rig.telemetry.journeys).event)
        await rig.telemetry.setOwner("u1")
        await rig.telemetry.record(
            ClientEvent.beginProcessStarted(env: rig.telemetry.journeys).event)
        #expect(await rig.store.entries.map(\.open) == [true, false])
    }
}
