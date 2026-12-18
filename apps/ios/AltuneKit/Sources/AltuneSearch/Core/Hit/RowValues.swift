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
        public let state: SaveState
        public let explanation: String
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
    public let error: String?
}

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
        details = Format.line(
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
    public let id: TrackID
    public let title: String
    public let line: String
    public let status: String

    package init(_ track: LibraryTrack) {
        id = track.id
        title = track.title
        line = Format.line([track.artist, track.album].compactMap { $0 })
        status = Format.line(
            [
                track.durationSeconds.map { Format.duration(seconds: $0) },
                Self.statusText(track.status),
            ]
            .compactMap { $0 })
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
    public let links: [String]

    init(label: String, value: String, links: [String] = []) {
        self.label = label
        self.value = value
        self.links = links
    }

    public var id: String { label }
}
