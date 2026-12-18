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
            ActionButton(.discoverResultRetry, perform: save) { label }
        } else {
            JourneyActionButton(
                begin: {
                    ClientEvent.beginAddTapped(env: $0, searchID: actions.originSearchID?.value)
                },
                perform: { journey in
                    searchEvents?.added(hit, journey: journey)
                    save()
                },
                label: { label }
            )
        }
    }

    private func save() {
        Task { await actions.save(hit) }
    }
}
