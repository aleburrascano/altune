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
