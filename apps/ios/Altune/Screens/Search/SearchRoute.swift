import AltuneLibrary
import AltuneSearch

enum SearchRoute: Hashable {
    case track(DetailTarget)
    case album(DetailTarget)
    case artist(DetailTarget)
    case unreleased(DetailTarget)
    case featuring(FeaturedArtist)

    /// The route pattern the web app reports for the same screen, never the ids in it.
    var telemetryRoute: String {
        switch self {
        case .track: "/track/:provider/:externalId"
        case .album: "/album/:provider/:externalId"
        case .artist: "/artist/:provider/:externalId"
        case .unreleased: "/artist/:provider/:externalId/unreleased"
        case .featuring: "/library/featuring"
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
