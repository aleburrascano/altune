import AltuneStrings
import Foundation

public struct UnreleasedRowValue: Equatable, Sendable, Identifiable {
    public let id: IdentityKey
    public let title: String
    public let details: String
    public let coverURL: URL?
    public let openURL: URL?
    public let openLabel: String?
    public let versions: [VersionRowValue]
    public private(set) var card: UnreleasedCardState
    public let saveHit: Hit
    public let geniusURL: URL?
    public private(set) var error: String?

    package static let minimumGroupedVersions = 2

    public init(_ hit: UnreleasedHit) {
        card = UnreleasedCard.state(for: hit, artistName: hit.artistName)
        saveHit = UnreleasedCard.asHit(hit, artistName: hit.artistName)
        geniusURL = hit.geniusURL
        id = hit.identityKey
        title = hit.title
        details = DetailLine.joining(
            [
                hit.artistName,
                hit.releaseDate ?? Strings.Search.Unreleased.NoRelease.status,
                hit.quality,
                hit.offStreaming ? Strings.Search.Unreleased.OffStreaming.status : nil,
            ]
            .compactMap { $0 }
            .filter { !$0.isEmpty })
        coverURL = hit.coverURL
        openURL = hit.openURL
        openLabel = Self.openLabel(for: hit)
        versions = Self.groupedVersions(of: hit)
    }

    private static func openLabel(for hit: UnreleasedHit) -> String? {
        guard hit.openURL != nil else { return nil }
        guard let host = hit.openHost else {
            return Strings.Search.Unreleased.OpenWeb.label(title: hit.title)
        }
        return Strings.Search.Unreleased.Open.label(title: hit.title, host: host)
    }

    private static func groupedVersions(of hit: UnreleasedHit) -> [VersionRowValue] {
        guard hit.versions.count >= minimumGroupedVersions else { return [] }
        return hit.versions.enumerated().map {
            VersionRowValue(index: $0.offset, version: $0.element)
        }
    }

    package func shown(failure: String?, isSaving: Bool) -> UnreleasedRowValue {
        let row = failing(failure)
        return isSaving ? row.saving() : row
    }

    func failing(_ error: String?) -> UnreleasedRowValue {
        var row = self
        row.error = error
        return row
    }

    func saving() -> UnreleasedRowValue {
        var row = self
        row.card = .saving
        return row
    }

    public var saveTitle: String {
        card == .failed
            ? Strings.Search.Unreleased.Retry.action : Strings.Search.Unreleased.Save.action
    }

    public var saveLabel: String {
        card == .failed
            ? Strings.Search.Unreleased.Retry.label(title: title)
            : Strings.Search.Unreleased.Save.label(title: title)
    }

    public var versionsText: String? {
        versions.isEmpty ? nil : Strings.Search.Versions.count(count: versions.count)
    }

    public var versionsLabel: String? {
        versions.isEmpty
            ? nil : Strings.Search.Versions.Show.label(count: versions.count, title: title)
    }
}

extension UnreleasedHit {
    package var saveHit: Hit {
        UnreleasedRowValue(self).saveHit
    }
}
