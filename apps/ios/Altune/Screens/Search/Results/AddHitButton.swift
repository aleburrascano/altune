import AltunePlayerWiring
import AltuneSearch
import AltuneTelemetry
import SwiftUI

struct AddHitButton<Label: View>: View {
    let hit: Hit
    let actions: RowActions
    @ViewBuilder let label: Label

    @Environment(\.searchEvents) private var searchEvents

    var body: some View {
        if actions.isRetry(hit) {
            ActionButton(.discoverResultRetry) {
                SaveTaps.retry(hit, actions: actions)
            } label: {
                label
            }
            .disabled(actions.isSaving(hit))
        } else {
            JourneyActionButton(
                begin: {
                    ClientEvent.beginAddTapped(env: $0, searchID: actions.originSearchID?.value)
                },
                perform: { SaveTaps.add(hit, actions: actions, events: searchEvents, journey: $0) },
                label: { label }
            )
            .disabled(actions.isSaving(hit))
        }
    }
}
