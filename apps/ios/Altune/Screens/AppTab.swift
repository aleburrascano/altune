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

    var systemImage: String {
        switch self {
        case .discover: "safari"
        case .library: "books.vertical"
        case .settings: "gearshape"
        }
    }
}
