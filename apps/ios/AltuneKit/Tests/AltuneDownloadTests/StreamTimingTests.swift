import AltuneDownload
import AltuneTestCases
import Foundation
import Testing

private struct TimingCases: Decodable {
    struct Delay: Decodable {
        let name: String
        let attempt: Int
        let minimumMs: Double
        let random: Double
        let expectMs: Double
    }

    struct RetryAfter: Decodable {
        let name: String
        let header: String?
        let nowMs: Double
        let expectMs: Double
    }

    let reconnectDelay: [Delay]
    let retryAfter: [RetryAfter]
}

@Suite(.timeLimit(.minutes(1)))
struct StreamTimingTests {
    @Test("every shared reconnect delay and Retry-After case waits the same")
    func shared() throws {
        let file = try TestCases.decode(TimingCases.self, at: "download/stream.json")
        #expect(!file.reconnectDelay.isEmpty && !file.retryAfter.isEmpty)
        for test in file.reconnectDelay {
            let delay = StreamTiming.reconnectDelayMilliseconds(
                attempt: test.attempt, minimumMilliseconds: test.minimumMs, random: test.random)
            #expect(delay == test.expectMs, "\(test.name)")
        }
        for test in file.retryAfter {
            let wait = StreamTiming.retryAfterMilliseconds(
                header: test.header, now: Date(timeIntervalSince1970: test.nowMs / 1_000))
            #expect(wait == test.expectMs, "\(test.name)")
        }
    }
}
