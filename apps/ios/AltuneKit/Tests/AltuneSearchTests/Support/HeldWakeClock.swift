import AltuneAuthTesting
import AltuneShared
import AltuneTestSupport
import Foundation

final class HeldWakeClock: WallClock {
    let manual: ManualWallClock
    let woke = CallLog<Date>()
    let wakes = Gate()

    init(manual: ManualWallClock) {
        self.manual = manual
    }

    func now() -> Date {
        manual.now()
    }

    func sleep(until deadline: Date) async throws {
        try await manual.sleep(until: deadline)
        await woke.record(deadline)
        await wakes.passEvenIfCancelled()
    }
}
