import AltuneTelemetry
import AltuneTelemetryTesting
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct TelemetrySaveTests {
    private typealias Rig = TelemetryRig

    @Test("saves are held back inside the window and made when a flush ends")
    func coalescesSaves() async throws {
        let rig = Rig(persistWindowMs: OutboxPersistence.windowMs)
        await rig.sender.onSend { _ in .failure(.network) }
        await rig.record(3)
        #expect(await rig.store.saveCount == 1)
        #expect(await rig.store.entries.count == 1)

        await rig.telemetry.flush()
        #expect(await rig.store.entries.count == 3)

        rig.clock.advance(by: Double(OutboxPersistence.windowMs) / 1_000)
        let saves = await rig.store.saveCount
        await rig.record()
        #expect(await rig.store.saveCount == saves + 1)
        #expect(await rig.store.entries.count == 4)
    }

    @Test("a dispose writes what a window held back")
    func disposeSaves() async throws {
        let rig = Rig(persistWindowMs: OutboxPersistence.windowMs)
        await rig.record(2)
        await rig.telemetry.dispose()
        #expect(await rig.store.entries.count == 2)
    }
}
