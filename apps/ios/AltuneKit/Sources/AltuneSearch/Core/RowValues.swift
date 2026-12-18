import AltuneStrings
import Foundation

public struct ResultRowValue: Equatable, Sendable, Identifiable {
    public struct Play: Equatable, Sendable {
        public let text: String
        public let label: String
    }

    public struct Save: Equatable, Sendable {
        public let text: String
        public let label: String
        public let isEnabled: Bool
    }

    public struct Favorite: Equatable, Sendable {
        public let text: String
        public let label: String
        public let isOn: Bool
        public let isEnabled: Bool
        public let isWorking: Bool
    }

    public let id: String
    public let hit: Hit
    public let title: String
    public let line: String
    public let imageURL: URL?
    public let isRound: Bool
    public let libraryNote: String?
    public let detail: DetailTarget?
    public let play: Play?
    public let save: Save?
    public let favorite: Favorite
}

public struct UnreleasedRowValue: Equatable, Sendable, Identifiable {
    public let id: String
    public let title: String
    public let details: String
    public let coverURL: URL?
    public let openURL: URL?
    public let openLabel: String?
    public let versions: [VersionRowValue]
    public let card: UnreleasedCardState
    public let saveHit: Hit
    public let geniusURL: URL?

    package static let minimumGroupedVersions = 2

    public init(_ hit: UnreleasedHit) {
        card = UnreleasedCard.state(for: hit, artistName: hit.artistName)
        saveHit = UnreleasedCard.asHit(hit, artistName: hit.artistName)
        geniusURL = hit.geniusURL
        id = hit.identityKey
        title = hit.title
        details = [
            hit.artistName,
            hit.releaseDate ?? Strings.Search.Unreleased.NoRelease.status,
            hit.quality,
            hit.offStreaming ? Strings.Search.Unreleased.OffStreaming.status : nil,
        ]
        .compactMap { $0 }
        .filter { !$0.isEmpty }
        .joined(separator: " · ")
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

    public var versionsText: String? {
        versions.isEmpty ? nil : Strings.Search.Versions.count(count: versions.count)
    }

    public var versionsLabel: String? {
        versions.isEmpty
            ? nil : Strings.Search.Versions.Show.label(count: versions.count, title: title)
    }
}

public struct VersionRowValue: Equatable, Sendable, Identifiable {
    public let id: String
    public let text: String
    public let quality: String?

    init(index: Int, version: UnreleasedVersion) {
        id = "\(index):\(version.title)"
        text = version.label ?? version.title
        quality = version.quality
    }
}

public struct LibraryRowValue: Equatable, Sendable, Identifiable {
    public let id: String
    public let title: String
    public let line: String
    public let status: String

    package init(_ track: LibraryTrack) {
        id = track.id
        title = track.title
        line = [track.artist, track.album].compactMap { $0 }.joined(separator: " · ")
        let length = track.durationSeconds.map { "\(Format.duration(seconds: $0)) · " } ?? ""
        status = length + Self.statusText(track.status)
    }

    private static func statusText(_ status: OwnedStatus) -> String {
        switch status {
        case .pending:
            return Strings.Library.Track.Pending.status
        case .failed:
            return Strings.Library.Track.Failed.status
        case .ready, .unknown:
            return Strings.Library.Track.Ready.status
        }
    }
}

public struct FactValue: Equatable, Sendable, Identifiable {
    public let label: String
    public let value: String

    public var id: String { label }
}

extension Hit {
    public var facts: [FactValue] {
        facts(enrichment: .none)
    }
}
