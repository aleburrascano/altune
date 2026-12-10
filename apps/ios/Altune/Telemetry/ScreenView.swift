import AltunePlayerWiring
import AltuneSearch
import SwiftUI

private struct TelemetryRecorderKey: EnvironmentKey {
    static let defaultValue = TelemetryRecorder.silent
}

extension EnvironmentValues {
    /// Where screens report what happens on them. Silent unless the app sets it.
    var telemetry: TelemetryRecorder {
        get { self[TelemetryRecorderKey.self] }
        set { self[TelemetryRecorderKey.self] = newValue }
    }
}

private struct ResultTappedKey: EnvironmentKey {
    static let defaultValue: @MainActor @Sendable (Hit) -> Void = { _ in }
}

extension EnvironmentValues {
    /// Called when a search result is opened; the results screen sets it, since it knows the list.
    var resultTapped: @MainActor @Sendable (Hit) -> Void {
        get { self[ResultTappedKey.self] }
        set { self[ResultTappedKey.self] = newValue }
    }
}

extension View {
    /// Records a `screen_view` for `route` each time the screen appears. Routes follow the web
    /// app's, such as `/search` and `/track/:provider/:externalId`.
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
