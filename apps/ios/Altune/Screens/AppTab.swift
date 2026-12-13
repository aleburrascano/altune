import AltuneIcons
import AltuneStrings
import AltuneTelemetry

enum AppTab: CaseIterable, Hashable {
    case discover
    case library
    case favorites
    case settings

    var title: String {
        switch self {
        case .discover: Strings.Search.Discover.title
        case .library: Strings.Library.Screen.title
        case .favorites: Strings.Favorites.Screen.title
        case .settings: Strings.Settings.Screen.title
        }
    }

    var route: String {
        switch self {
        case .discover: Screen.search.route
        case .library: Screen.library.route
        case .favorites: Screen.favorites.route
        case .settings: Screen.settings.route
        }
    }

    var icon: Icon {
        switch self {
        case .discover: Icon.discover
        case .library: Icon.library
        case .favorites: Icon.favorite
        case .settings: Icon.settings
        }
    }
}
