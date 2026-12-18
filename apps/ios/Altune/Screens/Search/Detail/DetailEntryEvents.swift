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
    static func resultPicked(
        _ events: SearchEvents?, hit: Hit, among hits: [Hit], page: SearchPage?
    ) {
        let position = hits.firstIndex(of: hit) ?? 0
        let top = page?.topResult?.resultSignature
        events?.resultPicked(
            hit: hit, position: position,
            wasTopResult: top != nil && top == hit.resultSignature,
            searchID: page?.searchID)
    }
}
