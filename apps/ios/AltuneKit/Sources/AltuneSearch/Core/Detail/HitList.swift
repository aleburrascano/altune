package enum ProviderOutcome: Equatable, Sendable {
    case answered
    case pending
    case failed
}

package protocol ListedHits: Sendable {
    var hits: [Hit] { get }
}

public struct HitList: Equatable, ListedHits {
    static let unserved = HitList(items: [], outcome: .failed)

    let items: [Hit]
    let outcome: ProviderOutcome

    package init(items: [Hit], outcome: ProviderOutcome = .answered) {
        self.items = items
        self.outcome = outcome
    }

    package var hits: [Hit] {
        items
    }
}

public struct ArtistContent: Equatable, ListedHits {
    let topTracks: HitList
    let albums: HitList

    package var hits: [Hit] {
        topTracks.items + albums.items
    }

    package init(topTracks: HitList, albums: HitList) {
        self.topTracks = topTracks
        self.albums = albums
    }
}
