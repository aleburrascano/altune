import AltunePlayerWiring
import AltuneSearch
import AltuneTelemetry

enum SearchTaps {
    @MainActor
    static func submitted(_ telemetry: TelemetryRecorder, _ events: SearchEvents?) {
        events?.submitted(telemetry.begin { ClientEvent.beginSearchSubmitted(env: $0) })
    }

    @MainActor
    static func added(_ hit: Hit, _ telemetry: TelemetryRecorder, _ events: SearchEvents?) {
        events?.added(
            key: RowActions.saveKey(hit),
            journey: telemetry.begin { ClientEvent.beginAddTapped(env: $0) })
    }
}
