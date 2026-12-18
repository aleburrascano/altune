import AltuneSearch
import AltuneTelemetry

public enum ResultTaps {
    @MainActor
    public static func record(
        _ pick: ResultPick,
        firstSearchID: SearchID?,
        telemetry: TelemetryRecorder,
        events: SearchEvents?
    ) {
        let journey = telemetry.begin {
            ClientEvent.beginResultTapped(env: $0, searchID: firstSearchID?.value)
        }
        events?.resultTapped(journey, hit: pick.hit, searchID: firstSearchID)
        events?.resultPicked(
            hit: pick.hit, position: pick.position, wasTopResult: pick.wasTopResult,
            searchID: pick.searchID)
        telemetry.record(
            ResultClicks.event(tapped: pick.hit, among: pick.among, searchID: pick.searchID))
    }
}

public enum SaveTaps {
    @MainActor
    public static func add(
        _ hit: Hit, actions: RowActions, events: SearchEvents?, journey: Journey<AddTappedStart>
    ) {
        events?.added(hit, journey: journey)
        retry(hit, actions: actions)
    }

    @MainActor
    public static func retry(_ hit: Hit, actions: RowActions) {
        Task { await actions.save(hit) }
    }
}
