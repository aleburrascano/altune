import AltunePlayback
import AltuneTelemetry
import Foundation

public struct TelemetryRecorder: Sendable {
    private let send: @Sendable (ClientEvent) -> Void

    public init(send: @escaping @Sendable (ClientEvent) -> Void) {
        self.send = send
    }

    public init(_ telemetry: Telemetry) {
        let (events, continuation) = AsyncStream.makeStream(of: ClientEvent.self)
        Task {
            for await event in events { await telemetry.record(event) }
        }
        send = { event in continuation.yield(event) }
    }

    public static let silent = TelemetryRecorder { _ in }

    public func record(_ event: ClientEvent) {
        send(event)
    }

    public func screenView(route: String) {
        send(.screenView(route: route))
    }
}

public struct TelemetryPlayStartSink: PlayStartSink {
    private let recorder: TelemetryRecorder

    public init(recorder: TelemetryRecorder) {
        self.recorder = recorder
    }

    public func record(_ payload: PlayStartPayload) async {
        recorder.record(ClientEvent(type: .playStart, payload: Self.body(payload)))
    }

    static func body(_ payload: PlayStartPayload) -> Payload {
        payload.mapValues { value in
            switch value {
            case .number(let number): .int(number)
            case .flag(let flag): .bool(flag)
            case .text(let text): .string(text)
            }
        }
    }
}

public enum PlayerTelemetry {
    private static let remembered = 8

    @MainActor
    public static func bindListenSignals(player: PlayerController, recorder: TelemetryRecorder) {
        var state = ListenState.idle
        var recent: [QueueTrack] = []
        player.observe { snapshot in
            if let current = snapshot.current, !recent.contains(where: { $0.key == current.key }) {
                recent.append(current)
                if recent.count > remembered { recent.removeFirst() }
            }
            let step = ListenSignals.next(state, listenSnapshot(snapshot))
            state = step.state
            for signal in step.signals {
                guard let track = recent.first(where: { $0.key == signal.track.key }) else {
                    continue
                }
                recorder.record(event(for: signal, track: track))
            }
        }
    }

    static func listenSnapshot(_ snapshot: PlayerSnapshot) -> ListenSnapshot {
        ListenSnapshot(
            track: snapshot.current.map {
                ListenTrack(key: $0.key, durationSeconds: $0.durationSeconds.map { Int($0) })
            },
            phase: phase(snapshot.phase),
            positionMs: snapshot.positionMs,
            durationMs: snapshot.durationMs)
    }

    private static func phase(_ phase: PlayerPhase) -> ListenPhase {
        switch phase {
        case .idle: .idle
        case .loading: .loading
        case .playing: .playing
        case .paused: .paused
        case .ended: .ended
        case .failed: .failed
        }
    }

    static func event(for signal: ListenSignal, track: QueueTrack) -> ClientEvent {
        DiscoveryEvents.listen(
            signal.type,
            track: ListenedTrack(
                title: track.title,
                artist: track.artist,
                sourceKind: track.trackID == nil ? .preview : .library,
                trackID: track.trackID,
                surface: nil,
                resultSignature: track.resultSignature,
                searchID: track.searchID),
            dwellMs: signal.dwellMs.map(Double.init))
    }

    @MainActor
    public static func bindFailures(
        player: PlayerController,
        report: @escaping @Sendable (ErrorFacts) -> Void
    ) {
        var last: PlayFailure?
        player.observe { snapshot in
            defer { last = snapshot.failure }
            guard let failure = snapshot.failure, failure != last else { return }
            report(ErrorFacts(message: failure.message))
        }
    }
}
