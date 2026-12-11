import AltunePlayerWiring
import AltuneSearch
import SwiftUI

private struct TelemetryRecorderKey: EnvironmentKey {
    static let defaultValue = TelemetryRecorder.silent
}

extension EnvironmentValues {
    var telemetry: TelemetryRecorder {
        get { self[TelemetryRecorderKey.self] }
        set { self[TelemetryRecorderKey.self] = newValue }
    }
}

private struct ResultTappedKey: EnvironmentKey {
    static let defaultValue: @MainActor @Sendable (Hit) -> Void = { _ in }
}

extension EnvironmentValues {
    var resultTapped: @MainActor @Sendable (Hit) -> Void {
        get { self[ResultTappedKey.self] }
        set { self[ResultTappedKey.self] = newValue }
    }
}

extension View {
    func screenView(_ route: String) -> some View {
        modifier(ScreenViewModifier(route: route))
    }
}

private struct ScreenViewModifier: ViewModifier {
    let route: String

    @Environment(\.telemetry) private var telemetry

    func body(content: Content) -> some View {
        content.onAppear { telemetry.screenView(route: route) }
    }
}
