import AltunePlayback
import AltuneTelemetry
import Foundation

/// Hands an event to telemetry without the caller waiting or catching anything: telemetry never
/// throws into the app, and a failed send is queued.
public struct TelemetryRecorder: Sendable {
    private let send: @Sendable (ClientEvent) -> Void

    public init(send: @escaping @Sendable (ClientEvent) -> Void) {
        self.send = send
    }

    public init(_ telemetry: Telemetry) {
        send = { event in Task { await telemetry.record(event) } }
    }

    /// Drops every event, for previews and the screen captures.
    public static let silent = TelemetryRecorder { _ in }

    public func record(_ event: ClientEvent) {
        send(event)
    }

    public func screenView(route: String) {
        send(.screenView(route: route))
    }
}

/// Where a finished play start goes: the outbox, as a `play_start` event.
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

/// The player's own events for telemetry: why playback failed. (The listen events `play`,
/// `skip` and `completed` are bound here once the shared state machine lands in
/// `AltuneTelemetry`.)
public enum PlayerTelemetry {
    /// Reports each new playback failure once, as a `client_error` from the `playback` source.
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
