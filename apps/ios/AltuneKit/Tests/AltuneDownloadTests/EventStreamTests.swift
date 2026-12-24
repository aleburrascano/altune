import AltuneDownload
import Testing

@MainActor
@Suite("Keeping the event stream open", .timeLimit(.minutes(1)))
struct EventStreamTests {
    private let rig = StreamRig()
    private var opener: FakeOpener { rig.opener }
    private var clock: ManualScheduler { rig.clock }
    private var frames: Recorder<ServerFrame> { rig.frames }
    private var states: Recorder<StreamState> { rig.states }
    private var stream: EventStream { rig.stream }

    @Test("it connects, goes live on the first bytes and hands over each frame")
    func connects() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        #expect(states.values == [.connecting])

        opener.push(StreamRig.started)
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
        opener.push(StreamRig.started)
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
        opener.push(StreamRig.started)
        opener.push(StreamRig.started)
        await eventually { frames.values.count == 2 }
        #expect(states.values == [.connecting, .live])

        opener.end()
        await eventually { states.values.last == .down }
        clock.advance(1_000)
        await eventually { opener.streams.count == 2 }
        opener.push(StreamRig.started, to: 1)
        await eventually { frames.values.count == 3 }

        #expect(states.values == [.connecting, .live, .down, .live])
        stream.stop()
    }

    @Test("a refused connection backs off one, then two seconds, with no bytes between")
    func backsOff() async {
        let rig = StreamRig(
            FakeOpener(
                .refused(status: 503, retryAfter: nil), .refused(status: 503, retryAfter: nil)))
        rig.stream.start()
        await eventually { rig.states.values == [.connecting, .down] }
        rig.clock.advance(1_000)
        await eventually { rig.states.values == [.connecting, .down, .down] }
        rig.clock.advance(1_999)
        #expect(rig.opener.requests.count == 2)
        rig.clock.advance(1)
        await eventually { rig.opener.requests.count == 3 }

        rig.stream.stop()
    }

    @Test("a refusal with Retry-After waits at least that long")
    func retryAfter() async {
        let rig = StreamRig(FakeOpener(.refused(status: 429, retryAfter: "10")))
        rig.stream.start()
        await eventually { rig.states.values.last == .down }
        rig.clock.advance(9_999)
        #expect(rig.opener.requests.count == 1)
        rig.clock.advance(1)
        await eventually { rig.opener.requests.count == 2 }
        rig.stream.stop()
    }

    @Test("60 seconds with no bytes is a dead connection: it drops it and reconnects")
    func silence() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push(StreamRig.started)
        await eventually { frames.values.count == 1 }

        clock.advance(59_999)
        #expect(states.values.last == .live)
        clock.advance(1)
        await eventually { states.values.last == .down }
        clock.advance(1_000)
        await eventually { opener.requests.count == 2 }

        #expect(opener.requests.last?.lastEventID == "evt-41")
        stream.stop()
    }

    @Test("a request with no answer for 60 seconds is given up, and a late answer changes nothing")
    func neverAnswered() async {
        let rig = StreamRig(FakeOpener(.answersLate, .live))
        rig.stream.start()
        await eventually { rig.opener.requests.count == 1 }

        rig.clock.advance(60_000)
        await eventually("the silent request was not given up") {
            rig.states.values.last == .down
        }
        rig.clock.advance(1_000)
        await eventually { rig.opener.streams.count == 1 }
        rig.opener.push("id: 1\ndata: {}\n\n")
        await eventually { rig.frames.values.count == 1 }

        rig.opener.answerLate()
        await eventually { rig.opener.streams.count == 2 }
        rig.opener.push("id: late\ndata: {}\n\n", to: 1)
        await startedTasksRan()
        rig.opener.push("id: 2\ndata: {}\n\n")
        await eventually { rig.frames.values.last?.id == "2" }

        #expect(rig.frames.values.map(\.id) == ["1", "2"])
        #expect(rig.states.values == [.connecting, .down, .live])
        rig.stream.stop()
    }

    @Test("each lost connection is logged with why and the number of its attempt")
    func logsAttempts() async {
        let rig = StreamRig(FakeOpener(.refused(status: 503, retryAfter: nil), .fails(.offline)))
        rig.stream.start()
        await eventually { rig.states.values.count == 2 }
        rig.clock.advance(1_000)
        await eventually { rig.states.values.count == 3 }
        rig.clock.advance(2_000)
        await eventually { rig.opener.streams.count == 1 }
        rig.clock.advance(60_000)
        await eventually { rig.states.values.count == 4 }

        #expect(
            rig.warnings.values == [
                "the event stream was refused (status 503); reconnecting (attempt 1)",
                "the event stream failed (offline); reconnecting (attempt 2)",
                "the event stream went quiet; reconnecting (attempt 3)",
            ])
        rig.stream.stop()
    }

    @Test("a heartbeat chunk restarts the silence clock")
    func heartbeat() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push(": hi\n\n")
        await eventually { states.values.last == .live }

        clock.advance(40_000)
        opener.push(": hi\n\n")
        await eventually { clock.delays.count == 3 }
        clock.advance(40_000)

        #expect(states.values.last == .live)
        #expect(opener.requests.count == 1)
        stream.stop()
    }

    @Test("starting again right after a stop opens one connection, not two")
    func restart() async {
        stream.start()
        await eventually { opener.streams.count == 1 }

        stream.stop()
        stream.start()
        await eventually { opener.streams.count == 2 }
        opener.push(StreamRig.started, to: 1)
        await eventually { frames.values.count == 1 }
        clock.advance(30_000)
        await startedTasksRan()

        #expect(!states.values.contains(.down))
        #expect(opener.requests.count == 2)
        stream.stop()
    }

    @Test("a connection stopped before it began asks for nothing and never acts for a new one")
    func stoppedBeforeItBegan() async {
        stream.start()
        stream.stop()
        await startedTasksRan()
        #expect(opener.requests.isEmpty)
        #expect(clock.pending == 0)

        stream.start()
        stream.stop()
        stream.start()
        await eventually { !opener.streams.isEmpty }
        opener.push(StreamRig.started, to: opener.streams.count - 1)
        await eventually { frames.values.count == 1 }
        clock.advance(30_000)
        await startedTasksRan()

        #expect(opener.requests.count == 1)
        #expect(states.values.last == .live)
        stream.stop()
    }

    @Test("stopping ends the connection and leaves no timer behind")
    func stops() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push(StreamRig.started)
        await eventually { frames.values.count == 1 }

        opener.push(StreamRig.started)
        stream.stop()
        await startedTasksRan()

        #expect(clock.pending == 0)
        #expect(frames.values.count == 1)
        #expect(opener.requests.count == 1)
    }
}
