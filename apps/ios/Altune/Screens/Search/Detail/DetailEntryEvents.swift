import AltunePlayerWiring
import AltuneTelemetry

enum DetailEntryEvents {
    @MainActor
    static func resultTapped(_ telemetry: TelemetryRecorder, searchID: String?) {
        _ = telemetry.begin { ClientEvent.beginResultTapped(env: $0, searchID: searchID) }
    }
}
