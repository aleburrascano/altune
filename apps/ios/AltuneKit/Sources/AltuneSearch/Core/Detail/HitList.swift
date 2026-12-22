package enum ProviderOutcome: Equatable, Sendable {
    case answered
    case pending
    case failed
}

public struct HitList: Equatable, Sendable {
    package static let unserved = HitList(items: [], outcome: .failed)

    package let items: [Hit]
    package let outcome: ProviderOutcome

    package init(items: [Hit], outcome: ProviderOutcome = .answered) {
        self.items = items
        self.outcome = outcome
    }
}

public struct ArtistContent: Equatable, Sendable {
    package let topTracks: HitList
    package let albums: HitList

    package var hits: [Hit] {
        topTracks.items + albums.items
    }

    package init(topTracks: HitList, albums: HitList) {
        self.topTracks = topTracks
        self.albums = albums
    }
}
