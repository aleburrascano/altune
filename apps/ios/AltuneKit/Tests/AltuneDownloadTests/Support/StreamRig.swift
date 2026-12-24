import AltuneDownload
import Foundation

@MainActor
struct StreamRig {
    nonisolated static let started = frameText(
        id: "evt-41", event: "track_acquisition_started",
        json: WireBody.payload(of: "track_acquisition_started", about: "t1"))

    let opener: FakeOpener
    let clock = ManualScheduler()
    let frames = Recorder<ServerFrame>()
    let states = Recorder<StreamState>()
    let losses = Recorder<StreamState>()
    let warnings = Recorder<String>()
    let stream: EventStream

    init(_ opener: FakeOpener = FakeOpener()) {
        self.opener = opener
        stream = EventStream(
            EventStream.Dependencies(
                opener: opener, timers: clock, random: { 0 },
                now: { Date(timeIntervalSince1970: 0) }
            ),
            listener: EventStream.Listener(
                onFrame: { [frames] in frames.add($0) },
                onState: { [states] in states.add($0) },
                onEventsLost: { [losses, states] in
                    losses.add(states.values.last ?? .connecting)
                },
                warn: { [warnings] in warnings.add($0) }
            )
        )
    }
}

@MainActor
func startedTasksRan() async {
    await Task {}.value
}

@MainActor
func tasksRan() async {
    for _ in 0..<20 { await startedTasksRan() }
}
