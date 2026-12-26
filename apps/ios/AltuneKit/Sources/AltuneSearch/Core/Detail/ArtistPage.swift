import AltuneShared
import AltuneStrings

public enum ArtistSectionKind: Equatable, Hashable, Sendable, CaseIterable {
    case topSongs
    case albums
    case eps
    case singles
    case live
    case compilations
    case appearsOn
    case fansAlsoLike

    public var title: String {
        switch self {
        case .topSongs:
            return Strings.Search.Artist.TopTracks.title
        case .albums:
            return Strings.Search.Artist.Releases.title
        case .eps:
            return Strings.Search.Artist.Eps.title
        case .singles:
            return Strings.Search.Artist.SingleReleases.title
        case .live:
            return Strings.Search.Artist.Live.title
        case .compilations:
            return Strings.Search.Artist.Compilations.title
        case .appearsOn:
            return Strings.Search.Artist.AppearsOn.title
        case .fansAlsoLike:
            return Strings.Search.Artist.Similar.title
        }
    }

    public var emptyText: String {
        switch self {
        case .topSongs:
            return Strings.Search.Artist.TopTracks.empty
        case .albums, .eps, .singles, .live, .compilations, .appearsOn, .fansAlsoLike:
            return Strings.Search.Artist.Albums.empty
        }
    }
}

public struct ArtistSection: Equatable, Sendable {
    package let kind: ArtistSectionKind
    package let items: [Hit]
    package let isPartial: Bool

    package init(kind: ArtistSectionKind, items: [Hit], isPartial: Bool = false) {
        self.kind = kind
        self.items = items
        self.isPartial = isPartial
    }
}

public enum ArtistPage: Equatable, ListedHits {
    case served([ArtistSection])
    case unserved

    package var hits: [Hit] {
        switch self {
        case .served(let sections):
            return sections.flatMap(\.items)
        case .unserved:
            return []
        }
    }
}

public struct ArtistSectionView: Equatable, Sendable, Identifiable {
    public let id: Int
    public let kind: ArtistSectionKind
    public let view: ListView
    public let isPartial: Bool

    package init(id: Int, kind: ArtistSectionKind, view: ListView, isPartial: Bool = false) {
        self.id = id
        self.kind = kind
        self.view = view
        self.isPartial = isPartial
    }
}

extension Load where Value == ArtistPage {
    package var sectionViews: [ArtistSectionView] {
        guard case .loaded(.served(let sections)) = self, !sections.isEmpty else {
            return [ArtistSectionView(id: 0, kind: .topSongs, view: pageView)]
        }
        return sections.enumerated().map { place, section in
            ArtistSectionView(
                id: place, kind: section.kind, view: Self.view(of: section.items),
                isPartial: section.isPartial)
        }
    }

    package var pageView: ListView {
        switch self {
        case .loading:
            return .loading
        case .failed(let failure):
            return .error(Strings.Search.Load.failed(reason: failure.reason))
        case .loaded(.unserved):
            return .failed
        case .loaded(let page):
            return Self.view(of: page.hits)
        }
    }

    private static func view(of hits: [Hit]) -> ListView {
        hits.isEmpty ? .empty : .items(hits)
    }
}
