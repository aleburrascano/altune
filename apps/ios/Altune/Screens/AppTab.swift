import AltuneIcons
import AltuneStrings

enum AppTab: CaseIterable, Hashable {
    case discover
    case library
    case settings

    var title: String {
        switch self {
        case .discover: Strings.Search.Discover.title
        case .library: Strings.Library.Screen.title
        case .settings: Strings.Settings.Screen.title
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
