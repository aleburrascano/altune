import AltuneTelemetry
import SwiftUI

extension View {
    func onActionChange<Value: Equatable>(
        of value: Value,
        _ action: ActionName
    ) -> some View {
        modifier(ActionChangeModifier(value: value, action: action))
    }
}

private struct ActionChangeModifier<Value: Equatable>: ViewModifier {
    let value: Value
    let action: ActionName

    @Environment(\.telemetry) private var telemetry

    func body(content: Content) -> some View {
        content.onChange(of: value) { _, _ in telemetry.perform(action) }
    }
}
