import AltuneDownload
import AltuneTestCases
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct SharedCasesTests {
    @Test("the download case directory holds the six case files")
    func files() throws {
        #expect(
            try TestCases.jsonPaths(in: "download") == [
                "download/bar-display.json", "download/frames.json", "download/lifecycle.json",
                "download/refusal.json", "download/signals.json", "download/stream.json",
            ])
    }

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

    @Test("every shared lifecycle case steps the same")
    func lifecycle() throws {
        let file = try TestCases.decode(CaseFile<LifecycleCase>.self, at: "download/lifecycle.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            try check(test)
        }
    }

    @Test("every shared refusal case offers Retry the same, and every refusal has one")
    func refusal() throws {
        let file = try TestCases.decode(CaseFile<RefusalCase>.self, at: "download/refusal.json")
        for test in file.cases {
            let refused: [LifecycleEvent] = [
                .failed(trackID: "t1"),
                .retrySent(trackID: "t1"),
                .retryRefused(trackID: "t1", refusal: test.parsedRefusal),
            ]
            let state = (refused + test.events.map(\.parsed)).reduce(LifecycleState.empty) {
                Lifecycle.next($0, $1)?.state ?? $0
            }
            #expect(state.items.map(\.offersRetry) == [test.offersRetry], "\(test.name)")
        }
        for refusal in RetryRefusal.allCases {
            #expect(file.cases.contains { $0.parsedRefusal == refusal })
        }
    }

    private func check(_ test: LifecycleCase) throws {
        var state = test.state?.parsed ?? .empty
        var commands: [TimerCommand]? = []
        for event in events(of: test) {
            if let step = Lifecycle.next(state, event) {
                state = step.state
                commands = step.commands
            } else {
                commands = nil
            }
        }
        let expect = test.expect
        if expect.dropped == true {
            #expect(commands == nil, "\(test.name)")
        }
        if let expected = expect.state {
            let want = expected.parsed
            #expect(state.entries.mapValues(\.withoutRefusal) == want.entries, "\(test.name)")
            #expect(state.statuses == want.statuses, "\(test.name)")
            #expect(commands == expect.commands?.map(\.parsed), "\(test.name)")
        }
        if let count = expect.statusCount {
            #expect(state.statuses.count == count, "\(test.name)")
            for (id, status) in expect.statusesInclude ?? [:] {
                #expect(state.statuses[id]?.rawValue == status, "\(test.name) \(id)")
            }
            for id in expect.statusesAbsent ?? [] {
                #expect(state.statuses[id] == nil, "\(test.name) \(id)")
            }
        }
        if let count = expect.entryCount {
            #expect(state.entries.count == count, "\(test.name)")
            for (id, phase) in expect.entriesInclude ?? [:] {
                #expect(state.entries[id]?.phase.rawValue == phase, "\(test.name) \(id)")
            }
            for id in expect.entriesAbsent ?? [] {
                #expect(state.entries[id] == nil, "\(test.name) \(id)")
            }
        }
    }

    private func events(of test: LifecycleCase) -> [LifecycleEvent] {
        if let generate = test.generate {
            return (0..<generate.count).map {
                EventShape(
                    type: generate.type, trackId: "\(generate.prefix)\($0)", phase: nil,
                    timer: nil, meta: nil
                ).parsed
            }
        }
        return (test.events ?? []).map(\.parsed)
    }

    @Test("every shared signal case reads the same")
    func signals() throws {
        let file = try TestCases.decode(CaseFile<SignalCase>.self, at: "download/signals.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            let signal = Signals.of(test.frame.parsed)
            #expect(signal.recognised == test.expect.recognised, "\(test.name)")
            #expect(signal.lifecycle == test.expect.lifecycle?.parsed, "\(test.name)")
            #expect(signal.libraryChanged == test.expect.libraryChanged, "\(test.name)")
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
