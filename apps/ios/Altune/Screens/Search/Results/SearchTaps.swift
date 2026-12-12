import AltunePlayerWiring
import AltuneSearch
import AltuneTelemetry

enum SearchTaps {
    @MainActor
    static func submitted(_ telemetry: TelemetryRecorder, _ events: SearchEvents?) {
        events?.submitted(telemetry.begin { ClientEvent.beginSearchSubmitted(env: $0) })
    }

    @MainActor
    static func added(
        _ hit: Hit, _ actions: RowActions, _ telemetry: TelemetryRecorder, _ events: SearchEvents?
    ) {
        guard actions.canSave(hit), !actions.isRetry(hit) else { return }
        let searchID = actions.originSearchID
        events?.added(
            key: RowActions.saveKey(hit),
            journey: telemetry.begin { ClientEvent.beginAddTapped(env: $0, searchID: searchID) })
    }
}
