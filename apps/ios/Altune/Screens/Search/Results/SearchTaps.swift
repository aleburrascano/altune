import AltunePlayerWiring
import AltuneSearch
import AltuneTelemetry

enum SearchTaps {
    @MainActor
    static func submitted(_ telemetry: TelemetryRecorder, _ events: SearchEvents?) {
        events?.submitted(telemetry.begin { ClientEvent.beginSearchSubmitted(env: $0) })
    }
}
