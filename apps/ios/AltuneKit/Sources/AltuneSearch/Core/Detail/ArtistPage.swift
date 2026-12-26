import AltuneShared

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
        ""
    }

    public var emptyText: String {
        ""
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
        []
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
        []
    }

    package var pageView: ListView {
        .loading
    }
}
