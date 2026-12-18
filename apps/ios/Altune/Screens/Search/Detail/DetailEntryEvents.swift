import AltunePlayerWiring
import AltuneSearch
import AltuneTelemetry

enum DetailEntryEvents {
    @MainActor
    static func resultTapped(
        _ telemetry: TelemetryRecorder, _ events: SearchEvents?, hit: Hit, searchID: SearchID?
    ) {
        let journey = telemetry.begin {
            ClientEvent.beginResultTapped(env: $0, searchID: searchID?.value)
        }
        events?.resultTapped(journey, hit: hit, searchID: searchID)
    }

    @MainActor
    static func resultPicked(_ events: SearchEvents?, _ pick: ResultPick) {
        events?.resultPicked(
            hit: pick.hit, position: pick.position, wasTopResult: pick.wasTopResult,
            searchID: pick.searchID)
    }
}
