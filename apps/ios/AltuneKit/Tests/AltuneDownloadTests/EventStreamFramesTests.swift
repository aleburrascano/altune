import AltuneDownload
import Foundation
import Testing

@MainActor
@Suite("The frames of the event stream", .timeLimit(.minutes(1)))
struct EventStreamFramesTests {
    private let rig = StreamRig()
    private var opener: FakeOpener { rig.opener }
    private var stream: EventStream { rig.stream }

    @Test("a frame cut across two chunks is delivered once whole")
    func splitFrame() async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push("id: 9\nevent: x\n")
        opener.push("data: {\"a\":1}\n\n")
        await eventually { rig.frames.values.count == 1 }

        #expect(rig.frames.values.first?.data["a"] == .number(1))
        stream.stop()
    }

    @Test("a frame it cannot read, or that is too long, is named in the log and is a lost event")
    func droppedFrames() async {
        let endless = "id: 8\nevent: y\ndata: " + String(repeating: "y", count: 1_000_000)
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push(
            "id: 7\nevent: x\ndata: {broken\n\n" + endless + "\n\n" + StreamRig.started)
        await eventually { rig.frames.values.map(\.id).last == "evt-41" }

        #expect(rig.frames.values.count == 1)
        #expect(
            rig.warnings.values == [
                "dropped the x frame 7: its payload of 7 characters cannot be read",
                "dropped the y frame 8: it has 1000000 characters or more",
            ])
        #expect(rig.losses.values == [.live, .live])
        stream.stop()
    }

    @Test(
        "events are lost when the stream comes back with no event to go on from",
        arguments: [(": hi\n\n", [StreamState.live]), (StreamRig.started, [])])
    func lostWhileDown(heardFirst: String, losses: [StreamState]) async {
        stream.start()
        await eventually { opener.streams.count == 1 }
        opener.push(heardFirst)
        await eventually { rig.states.values.last == .live }
        #expect(rig.losses.values.isEmpty)

        opener.end()
        await eventually { rig.states.values.last == .down }
        rig.clock.advance(1_000)
        await eventually { opener.streams.count == 2 }
        opener.push(": hi\n\n", to: 1)
        await eventually { rig.states.values.last == .live }

        #expect(rig.losses.values == losses)
        stream.stop()
    }

    @Test("a stop while a frame is handled holds back the next ones, and resume asks for them")
    func stopsWhileHandling() async {
        let opener = FakeOpener()
        let handled = Recorder<EventID>()
        let running = Recorder<EventStream>()
        let stream = EventStream(
            EventStream.Dependencies(
                opener: opener, timers: ManualScheduler(), random: { 0 },
                now: { Date(timeIntervalSince1970: 0) }),
            listener: EventStream.Listener(
                onFrame: {
                    handled.add($0.id)
                    running.values.first?.stop()
                },
                onState: { _ in }, onEventsLost: {}, warn: { _ in }))
        running.add(stream)
        stream.start()
        await eventually { opener.streams.count == 1 }

        opener.push("id: 1\ndata: {}\n\nid: 2\ndata: {}\n\n")
        await eventually { !handled.values.isEmpty }
        await startedTasksRan()
        #expect(handled.values == ["1"])
        stream.resume()
        await eventually { opener.requests.count == 2 }

        #expect(opener.requests.last?.lastEventID == "1")
        stream.stop()
    }
}
