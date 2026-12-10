import AltuneSearch

enum SearchRoute: Hashable {
    case track(DetailTarget)
    case album(DetailTarget)
    case artist(DetailTarget)
    case unreleased(DetailTarget)

    init(_ target: DetailTarget) {
        switch target.kind {
        case .track: self = .track(target)
        case .album: self = .album(target)
        case .artist: self = .artist(target)
        }
    }
}
