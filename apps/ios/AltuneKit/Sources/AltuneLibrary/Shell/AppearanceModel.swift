import Observation

public enum AppearancePreference: String, CaseIterable, Identifiable, Sendable {
    case system
    case light
    case dark

    public var id: String {
        rawValue
    }

    public var title: String {
        switch self {
        case .system: return "System"
        case .light: return "Light"
        case .dark: return "Dark"
        }
    }
}

/// Whether the app follows the phone's light or dark setting or keeps one of them. The choice is
/// kept on the phone; a saved value that is not one of the three is the phone's setting.
@MainActor
@Observable
public final class AppearanceModel {
    public private(set) var preference: AppearancePreference

    @ObservationIgnored private let store: any AppearanceStore

    public init(store: any AppearanceStore) {
        self.store = store
        preference = store.read().flatMap(AppearancePreference.init(rawValue:)) ?? .system
    }

    public func select(_ preference: AppearancePreference) {
        guard preference != self.preference else { return }
        self.preference = preference
        store.write(preference.rawValue)
    }
}
