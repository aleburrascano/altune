import AltuneTelemetry
import SwiftUI

extension View {
    func onActionChange<Value: Equatable>(
        of value: Value,
        _ action: ActionName
    ) -> some View {
        modifier(ActionChangeModifier(value: value, action: action, journey: nil))
    }

    func onActionChange<Value: Equatable>(
        of value: Value,
        _ action: ActionName,
        journey: @escaping @MainActor (Value) -> Void
    ) -> some View {
        modifier(ActionChangeModifier(value: value, action: action, journey: journey))
    }
}

private struct ActionChangeModifier<Value: Equatable>: ViewModifier {
    let value: Value
    let action: ActionName
    let journey: (@MainActor (Value) -> Void)?

    @Environment(\.telemetry) private var telemetry

    func body(content: Content) -> some View {
        content.onChange(of: value) { _, new in
            if let journey {
                journey(new)
            } else {
                telemetry.perform(action)
            }
        }
    }
}
