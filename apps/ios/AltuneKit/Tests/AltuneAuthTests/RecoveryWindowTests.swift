import AltuneAuth
import AltuneAuthTesting
import AltuneTestCases
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct RecoveryWindowTests {
    private struct CaseFile: Decodable {
        let remaining: [Row]
    }

    private struct Row: Decodable {
        let name: String
        let openedAtMs: Int
        let nowMs: Int
        let expectMs: Int
        let expectOpen: Bool
    }

    private static func date(milliseconds: Int) -> Date {
        Date(timeIntervalSince1970: Double(milliseconds) / 1000)
    }

    @Test("every shared recovery window case reads the same")
    func shared() throws {
        let file = try TestCases.decode(CaseFile.self, at: "account/recovery-window.json")
        #expect(!file.remaining.isEmpty)
        for row in file.remaining {
            let clock = ManualWallClock(start: Self.date(milliseconds: row.nowMs))
            let window = RecoveryWindow(openedAt: Self.date(milliseconds: row.openedAtMs))
            #expect(window.remainingMilliseconds(by: clock) == row.expectMs, "\(row.name)")
            #expect(window.isOpen(by: clock) == row.expectOpen, "\(row.name)")
        }
    }

    @Test("a window opened by the clock closes after five minutes of that clock")
    func openedByClock() {
        let clock = ManualWallClock(start: Self.date(milliseconds: 5_000_000))
        let window = RecoveryWindow(openedBy: clock)
        #expect(window.isOpen(by: clock))

        clock.advance(by: 299.999)
        #expect(window.isOpen(by: clock))

        clock.advance(by: 0.001)
        #expect(!window.isOpen(by: clock))
        #expect(window.remainingMilliseconds(by: clock) == 0)
    }
}
