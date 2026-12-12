import AltuneLibrary
import AltuneSearch
import AltuneTelemetry
import SwiftUI

private struct OpenSearchRouteKey: EnvironmentKey {
    static var defaultValue: @MainActor (SearchRoute) -> Void { { _ in } }
}

extension EnvironmentValues {
    var openSearchRoute: @MainActor (SearchRoute) -> Void {
        get { self[OpenSearchRouteKey.self] }
        set { self[OpenSearchRouteKey.self] = newValue }
    }
}

enum SearchRoute: Hashable {
    case track(DetailTarget)
    case album(DetailTarget)
    case artist(DetailTarget)
    case unreleased(DetailTarget)
    case featuring(FeaturedArtist)

    var screen: Screen {
        switch self {
        case .track: .track
        case .album: .album
        case .artist: .artist
        case .unreleased: .artistUnreleased
        case .featuring: .libraryFeaturing
        }
    }

    init(_ target: DetailTarget) {
        switch target.kind {
        case .track: self = .track(target)
        case .album: self = .album(target)
        case .artist: self = .artist(target)
        }
    }
}
