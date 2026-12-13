import AltuneShared
import AltuneStrings
import Foundation

extension AcquisitionStatus {
    public var text: String {
        switch self {
        case .pending: return Strings.Library.Track.Pending.status
        case .failed: return Strings.Library.Track.Failed.status
        case .ready: return Strings.Library.Track.Ready.status
        }
    }
}

public enum LibraryDisplay {
    public static func line(_ track: LibraryEntry) -> String {
        track.album.map { "\(track.artist) \u{00B7} \($0)" } ?? track.artist
    }

    public static func line(_ album: AlbumGroup) -> String {
        var parts = [album.artist]
        if let year = album.year { parts.append(String(year)) }
        parts.append(Strings.Library.Tracks.count(count: album.trackCount))
        return parts.joined(separator: " \u{00B7} ")
    }

    public static func line(_ artist: ArtistGroup) -> String {
        Strings.Library.Tracks.count(count: artist.trackCount)
    }

    public static func line(_ playlist: Playlist, in zone: TimeZone = .current) -> String {
        var parts = [Strings.Library.Tracks.count(count: playlist.trackCount)]
        if let updated = playlist.updatedAt {
            parts.append(
                Strings.Library.Playlist.Updated.body(date: LibraryFormat.day(updated, in: zone)))
        }
        return parts.joined(separator: " \u{00B7} ")
    }

    public static func dates(_ playlist: Playlist, in zone: TimeZone = .current) -> String? {
        var parts: [String] = []
        if let created = playlist.createdAt {
            parts.append(
                Strings.Library.Playlist.Created.body(date: LibraryFormat.day(created, in: zone)))
        }
        if let updated = playlist.updatedAt {
            parts.append(
                Strings.Library.Playlist.Updated.body(date: LibraryFormat.day(updated, in: zone)))
        }
        return parts.isEmpty ? nil : parts.joined(separator: " \u{00B7} ")
    }

    public static func removed(_ count: Int, from playlist: String) -> String {
        Strings.Library.Playlist.RemoveTrack.Done.status(count: count, playlist: playlist)
    }

    public static func summary(trackCount: Int, totalDurationSeconds: Int) -> String {
        let tracks = Strings.Library.Tracks.count(count: trackCount)
        let minutes = Int((Double(totalDurationSeconds) / 60).rounded())
        return minutes < 1
            ? tracks : Strings.Library.Playlist.Summary.body(tracks: tracks, minutes: minutes)
    }

    public static func backfillSummary(_ total: BackfillTotal) -> String {
        Strings.Library.FeaturedArtists.Updated.status(
            updated: total.updated, scanned: total.scanned)
    }

    public static func bulkDeleteFailure(_ result: BulkDeleteResult) -> String? {
        guard !result.cancelled, result.deleted < result.requested else { return nil }
        let left = result.requested - result.deleted
        guard let failure = result.dominantFailure else {
            return Strings.Library.Selection.Skipped.failed(
                failed: left, requested: result.requested)
        }
        return Strings.Library.Selection.Partial.failed(
            failed: left, requested: result.requested, reason: failure.reason)
    }
}

public struct BackfillTotal: Equatable, Sendable {
    public let scanned: Int
    public let updated: Int

    public static let none = BackfillTotal(scanned: 0, updated: 0)

    public init(scanned: Int, updated: Int) {
        self.scanned = scanned
        self.updated = updated
    }
}

public struct BulkDeleteResult: Equatable, Sendable {
    public let requested: Int
    public let deletedIDs: [String]
    public let failures: [String: RequestFailure]
    public let cancelled: Bool

    public init(
        requested: Int,
        deletedIDs: [String],
        failures: [String: RequestFailure],
        cancelled: Bool
    ) {
        self.requested = requested
        self.deletedIDs = deletedIDs
        self.failures = failures
        self.cancelled = cancelled
    }

    public var deleted: Int { deletedIDs.count }

    public var skipped: Int { requested - deletedIDs.count - failures.count }

    public var dominantFailure: RequestFailure? {
        failures.values.first { $0 == .refused(.unauthorized) }
            ?? failures.min { $0.key < $1.key }?.value
    }
}
