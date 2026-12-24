import Foundation

package struct UnreleasedVersion: Equatable, Sendable {
    let title: String
    let label: String?
    let quality: String?

    package init(title: String, label: String? = nil, quality: String? = nil) {
        self.title = title
        self.label = label
        self.quality = quality
    }
}

public struct UnreleasedHit: Equatable, Sendable {
    let identityKey: IdentityKey
    public let title: String
    package var artistName: String?
    package var coverURL: URL?
    package var releaseDate: String?
    package var quality: String?
    package var versions: [UnreleasedVersion] = []
    package var openURL: URL?
    package var openHost: String?
    package var offStreaming: Bool = false
    package var geniusURL: URL?
    package var bestVersionTitle: String?
    package var audioLinks: [HitSource] = []
    package var ownership: Ownership?

    package init(identityKey: IdentityKey, title: String, _ fill: (inout Self) -> Void = { _ in }) {
        self.identityKey = identityKey
        self.title = title
        fill(&self)
    }
}
