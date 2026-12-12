import AltunePlayerWiring
import AltuneTelemetry
import SwiftUI

struct ActionButton<Label: View>: View {
    private let action: ActionName
    private let role: ButtonRole?
    private let perform: @MainActor () -> Void
    private let label: Label

    @Environment(\.telemetry) private var telemetry

    init(
        _ action: ActionName,
        role: ButtonRole? = nil,
        perform: @escaping @MainActor () -> Void,
        @ViewBuilder label: () -> Label
    ) {
        self.action = action
        self.role = role
        self.perform = perform
        self.label = label()
    }

    var body: some View {
        Button(role: role) {
            telemetry.perform(action)
            perform()
        } label: {
            label
        }
    }
}

extension ActionButton where Label == Text {
    init(
        _ title: String,
        action: ActionName,
        role: ButtonRole? = nil,
        perform: @escaping @MainActor () -> Void
    ) {
        self.init(action, role: role, perform: perform) { Text(title) }
    }
}

struct JourneyActionButton<Start: JourneyStart, Label: View>: View {
    private let begin: (JourneyEnv) -> StartedJourney<Start>
    private let role: ButtonRole?
    private let perform: @MainActor (Journey<Start>) -> Void
    private let label: Label

    @Environment(\.telemetry) private var telemetry

    init(
        begin: @escaping (JourneyEnv) -> StartedJourney<Start>,
        role: ButtonRole? = nil,
        perform: @escaping @MainActor (Journey<Start>) -> Void,
        @ViewBuilder label: () -> Label
    ) {
        self.begin = begin
        self.role = role
        self.perform = perform
        self.label = label()
    }

    var body: some View {
        Button(role: role) {
            perform(telemetry.begin(begin))
        } label: {
            label
        }
    }
}
