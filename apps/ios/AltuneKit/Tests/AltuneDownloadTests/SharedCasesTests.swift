import AltuneDownload
import AltuneTestCases
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct SharedCasesTests {
    @Test("every shared frame case parses the same")
    func frames() throws {
        let file = try TestCases.decode(CaseFile<FrameCase>.self, at: "download/frames.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            let parsed = FrameParser.parse(
                buffer: test.buffer, chunk: test.chunk, lastEventID: test.lastEventId)
            #expect(parsed.blocks == test.expect.blocks.map(\.parsed), "\(test.name)")
            #expect(parsed.remainder == test.expect.remainder, "\(test.name)")
            #expect(parsed.lastEventID == test.expect.lastEventId, "\(test.name)")
        }
    }

    @Test("every shared reconnect delay and Retry-After case waits the same")
    func timing() throws {
        let file = try TestCases.decode(StreamCaseFile.self, at: "download/stream.json")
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
