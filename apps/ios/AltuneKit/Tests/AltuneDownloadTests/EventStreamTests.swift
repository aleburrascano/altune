import AltuneDownload
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct EventStreamTests {
    private let opener: FakeOpener
    private let clock = ManualScheduler()
    private let frames: Recorder<ServerFrame>
    private let states: Recorder<StreamState>
    private let warnings: Recorder<String>
    private let stream: EventStream

    init() {
        self.init(FakeOpener())
    }

    init(_ opener: FakeOpener) {
        self.opener = opener
        let frames = Recorder<ServerFrame>()
        let states = Recorder<StreamState>()
        let warnings = Recorder<String>()
        self.frames = frames
        self.states = states
        self.warnings = warnings
        stream = EventStream(
            EventStream.Dependencies(
                opener: opener, scheduler: clock, random: { 0 },
                now: { Date(timeIntervalSince1970: 0) }
            ),
            onFrame: { frames.add($0) },
            onState: { states.add($0) },
            warn: { warnings.add($0) }
        )
    }

    private static let started = frameText(
        id: "evt-41", event: "track_acquisition_started", json: #"{"track_id":"t1"}"#)

    @Test("it connects, goes live on the first bytes and hands over each frame")
    func connects() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        #expect(states.values == [.connecting])

        opener.push(Self.started)
        await eventually { frames.values.count == 1 }

        #expect(states.values == [.connecting, .live])
        #expect(frames.values.first?.id == "evt-41")
        #expect(opener.requests.first?.lastEventID == "")
        stream.stop()
    }

    @Test("it reconnects after the stream ends and asks again from the last event it saw")
    func resumes() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push(Self.started)
        await eventually { frames.values.count == 1 }

        opener.end()
        await eventually { states.values.last == .down }
        clock.advance(999)
        #expect(opener.requests.count == 1)
        clock.advance(1)
        await eventually { opener.requests.count == 2 }

        #expect(opener.requests.last?.lastEventID == "evt-41")
        stream.stop()
    }

    @Test("it says it is live once for each connection, and again after it reconnects")
    func livePerConnection() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push(Self.started)
        opener.push(Self.started)
        await eventually { frames.values.count == 2 }
        #expect(states.values == [.connecting, .live])

        opener.end()
        await eventually { states.values.last == .down }
        clock.advance(1_000)
        await eventually { opener.streams.count == 2 }
        opener.push(Self.started, to: 1)
        await eventually { frames.values.count == 3 }

        #expect(states.values == [.connecting, .live, .down, .live])
        stream.stop()
    }

    @Test("a frame cut across two chunks is delivered once whole")
    func splitFrame() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push("id: 9\nevent: x\n")
        opener.push("data: {\"a\":1}\n\n")
        await eventually { frames.values.count == 1 }

        #expect(frames.values.first?.data["a"] == .number(1))
        stream.stop()
    }

    @Test("a refused connection backs off one, then two seconds, with no bytes between")
    func backsOff() async {
        let opener = FakeOpener(
            .refused(status: 503, retryAfter: nil), .refused(status: 503, retryAfter: nil))
        let test = Self(opener)
        test.stream.start()
        await eventually { test.opener.requests.count == 1 }
        await eventually { test.clock.pending == 1 }
        test.clock.advance(1_000)
        await eventually { test.opener.requests.count == 2 }
        await eventually { test.clock.pending == 1 }
        test.clock.advance(1_999)
        #expect(test.opener.requests.count == 2)
        test.clock.advance(1)
        await eventually { test.opener.requests.count == 3 }

        #expect(test.states.values.filter { $0 == .down }.count == 2)
        test.stream.stop()
    }

    @Test("a refusal with Retry-After waits at least that long")
    func retryAfter() async {
        let opener = FakeOpener(.refused(status: 429, retryAfter: "10"))
        let test = Self(opener)
        test.stream.start()
        await eventually { test.clock.pending == 1 && test.opener.requests.count == 1 }
        test.clock.advance(9_999)
        #expect(test.opener.requests.count == 1)
        test.clock.advance(1)
        await eventually { test.opener.requests.count == 2 }
        test.stream.stop()
    }

    @Test("60 seconds with no bytes is a dead connection: it drops it and reconnects")
    func silence() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push(Self.started)
        await eventually { frames.values.count == 1 }

        clock.advance(59_999)
        #expect(states.values.last == .live)
        clock.advance(1)
        await eventually { states.values.last == .down }
        await eventually { clock.pending == 1 }
        clock.advance(1_000)
        await eventually { opener.requests.count == 2 }

        #expect(opener.requests.last?.lastEventID == "evt-41")
        #expect(warnings.values.contains { $0.contains("quiet") })
        stream.stop()
    }

    @Test("a heartbeat chunk restarts the silence clock")
    func heartbeat() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push(": hi\n\n")
        await eventually { states.values.last == .live }

        clock.advance(40_000)
        opener.push(": hi\n\n")
        await eventually { clock.pending == 1 && clock.delays.count >= 3 }
        clock.advance(40_000)

        #expect(states.values.last == .live)
        #expect(opener.requests.count == 1)
        stream.stop()
    }

    @Test("a frame with an unreadable payload is logged and the next frame still arrives")
    func malformed() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push("data: {broken\n\n" + Self.started)
        await eventually { frames.values.count == 1 }

        #expect(warnings.values.contains { $0.contains("unreadable") })
        stream.stop()
    }

    @Test("starting again right after a stop opens one connection, not two")
    func restart() async {
        stream.start()
        await eventually { opener.streams.count == 1 }

        stream.stop()
        stream.start()
        await eventually { opener.streams.count == 2 }
        for _ in 0..<50 { await Task.yield() }

        #expect(!states.values.contains(.down))
        #expect(opener.requests.count == 2)
        #expect(clock.pending == 1)
        stream.stop()
    }

    @Test("stopping ends the connection and leaves no timer behind")
    func stops() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push(Self.started)
        await eventually { frames.values.count == 1 }

        stream.stop()
        opener.push(Self.started)
        for _ in 0..<50 { await Task.yield() }

        #expect(clock.pending == 0)
        #expect(frames.values.count == 1)
        #expect(opener.requests.count == 1)
    }
}
