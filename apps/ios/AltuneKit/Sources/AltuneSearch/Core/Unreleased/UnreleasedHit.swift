import AltuneStrings
import Foundation

public struct UnreleasedVersion: Equatable, Sendable {
    public let title: String
    public let label: String?
    public let quality: String?

    package init(title: String, label: String? = nil, quality: String? = nil) {
        self.title = title
        self.label = label
        self.quality = quality
    }
}

public struct UnreleasedHit: Equatable, Sendable {
    public let identityKey: IdentityKey
    public let title: String
    public let artistName: String?
    public let coverURL: URL?
    package let releaseDate: String?
    public let quality: String?
    public let versions: [UnreleasedVersion]
    public let openURL: URL?
    package let openHost: String?
    package let offStreaming: Bool
    public let geniusURL: URL?
    package let bestVersionTitle: String?
    package let audioLinks: [HitSource]
    package let ownership: Ownership?

    package init(
        identityKey: IdentityKey,
        title: String,
        artistName: String? = nil,
        coverURL: URL? = nil,
        releaseDate: String? = nil,
        quality: String? = nil,
        versions: [UnreleasedVersion] = [],
        openURL: URL? = nil,
        openHost: String? = nil,
        offStreaming: Bool = false,
        geniusURL: URL? = nil,
        bestVersionTitle: String? = nil,
        audioLinks: [HitSource] = [],
        ownership: Ownership? = nil
    ) {
        self.geniusURL = geniusURL
        self.bestVersionTitle = bestVersionTitle
        self.audioLinks = audioLinks
        self.ownership = ownership
        self.identityKey = identityKey
        self.title = title
        self.artistName = artistName
        self.coverURL = coverURL
        self.releaseDate = releaseDate
        self.quality = quality
        self.versions = versions
        self.openURL = openURL
        self.openHost = openHost
        self.offStreaming = offStreaming
    }
}

public struct UnreleasedList: Equatable, Sendable {
    package static let unserved = UnreleasedList(items: [], outcome: .failed)

    public let items: [UnreleasedHit]
    package let outcome: ProviderOutcome

    package init(items: [UnreleasedHit], outcome: ProviderOutcome = .answered) {
        self.items = items
        self.outcome = outcome
    }

    package init(items: [UnreleasedHit], isPending: Bool) {
        self.init(items: items, outcome: isPending ? .pending : .answered)
    }

    package var isPending: Bool {
        outcome == .pending
    }

    package var unservedText: String? {
        isServed ? nil : Strings.Search.Unreleased.Unavailable.failed
    }

    package var isServed: Bool {
        outcome != .failed
    }
}
