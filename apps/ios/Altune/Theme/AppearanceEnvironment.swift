import AltuneLibrary
import SwiftUI

extension AppearancePreference {
    var colorScheme: ColorScheme? {
        switch self {
        case .system: return nil
        case .light: return .light
        case .dark: return .dark
        }
    }
}

private struct AppearanceKey: EnvironmentKey {
    static var defaultValue: AppearanceModel? { nil }
}

extension EnvironmentValues {
    var appearance: AppearanceModel? {
        get { self[AppearanceKey.self] }
        set { self[AppearanceKey.self] = newValue }
    }
}
