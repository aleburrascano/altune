import AltuneIcons

enum AppTab: CaseIterable, Hashable {
    case discover
    case library
    case settings

    var title: String {
        switch self {
        case .discover: "Discover"
        case .library: "Library"
        case .settings: "Settings"
        }
    }

    var icon: Icon {
        switch self {
        case .discover: Icon.discover
        case .library: Icon.library
        case .settings: Icon.settings
        }
    }
}
