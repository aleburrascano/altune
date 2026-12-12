import AltunePlayerWiring
import AltuneTelemetry
import SwiftUI

extension View {
    func onActionTap(_ action: ActionName) -> some View {
        modifier(ActionTapModifier(action: action))
    }
}

private struct ActionTapModifier: ViewModifier {
    let action: ActionName

    @Environment(\.telemetry) private var telemetry

    func body(content: Content) -> some View {
        content.simultaneousGesture(TapGesture().onEnded { telemetry.perform(action) })
    }
}
