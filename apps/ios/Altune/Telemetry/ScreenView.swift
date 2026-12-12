import AltunePlayerWiring
import AltuneSearch
import AltuneTelemetry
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

private struct SearchEventsKey: EnvironmentKey {
    static var defaultValue: SearchEvents? { nil }
}

private struct AcquisitionJourneysKey: EnvironmentKey {
    static var defaultValue: AcquisitionJourneys? { nil }
}

extension EnvironmentValues {
    var searchEvents: SearchEvents? {
        get { self[SearchEventsKey.self] }
        set { self[SearchEventsKey.self] = newValue }
    }

    var acquisitions: AcquisitionJourneys? {
        get { self[AcquisitionJourneysKey.self] }
        set { self[AcquisitionJourneysKey.self] = newValue }
    }
}

private struct NavTapsKey: EnvironmentKey {
    static let defaultValue = NavTaps(recorder: .silent)
}

extension EnvironmentValues {
    var navTaps: NavTaps {
        get { self[NavTapsKey.self] }
        set { self[NavTapsKey.self] = newValue }
    }
}

private struct DetailHitKey: EnvironmentKey {
    static var defaultValue: Hit? { nil }
}

extension EnvironmentValues {
    var detailHit: Hit? {
        get { self[DetailHitKey.self] }
        set { self[DetailHitKey.self] = newValue }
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
    func screenView(_ screen: Screen) -> some View {
        modifier(ScreenViewModifier(screen: screen))
    }
}

private struct ScreenViewModifier: ViewModifier {
    let screen: Screen

    @Environment(\.telemetry) private var telemetry

    func body(content: Content) -> some View {
        content.onAppear { telemetry.screenView(screen) }
    }
}
