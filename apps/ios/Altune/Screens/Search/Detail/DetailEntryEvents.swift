import AltunePlayerWiring
import AltuneTelemetry

enum DetailEntryEvents {
    @MainActor
    static func resultTapped(
        _ telemetry: TelemetryRecorder, _ events: SearchEvents?, searchID: String?
    ) {
        let journey = telemetry.begin { ClientEvent.beginResultTapped(env: $0, searchID: searchID) }
        events?.resultTapped(journey, searchID: searchID)
    }
}
