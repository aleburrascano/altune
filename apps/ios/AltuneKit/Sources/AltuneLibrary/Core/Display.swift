import AltuneShared

extension AcquisitionStatus {
    public var text: String {
        switch self {
        case .pending: return "Downloading\u{2026}"
        case .failed: return "Download failed"
        case .ready: return "In library"
        }
    }
}

public enum LibraryDisplay {
    public static func countLabel(_ count: Int, _ noun: String) -> String {
        "\(count) \(noun)\(count == 1 ? "" : "s")"
    }

    public static func line(_ track: LibraryEntry) -> String {
        track.album.map { "\(track.artist) \u{00B7} \($0)" } ?? track.artist
    }

    public static func line(_ album: AlbumGroup) -> String {
        var parts = [album.artist]
        if let year = album.year { parts.append(String(year)) }
        parts.append(countLabel(album.trackCount, "track"))
        return parts.joined(separator: " \u{00B7} ")
    }

    public static func line(_ artist: ArtistGroup) -> String {
        countLabel(artist.trackCount, "track")
    }

    public static func line(_ playlist: Playlist) -> String {
        countLabel(playlist.trackCount, "track")
    }

    public static func summary(trackCount: Int, totalDurationSeconds: Int) -> String {
        let tracks = countLabel(trackCount, "track")
        let minutes = Int((Double(totalDurationSeconds) / 60).rounded())
        return minutes < 1 ? tracks : "\(tracks) \u{00B7} \(minutes) min"
    }

    public static func backfillSummary(_ total: BackfillTotal) -> String {
        "Updated \(total.updated) of \(total.scanned) tracks."
    }

    /// Nil when everything asked for is gone, or when the person stopped the run themselves.
    public static func bulkDeleteFailure(_ result: BulkDeleteResult) -> String? {
        guard !result.cancelled, result.deleted < result.requested else { return nil }
        let left = result.requested - result.deleted
        let tail = result.dominantFailure.map(\.advice) ?? "Try again."
        return "\(left) of \(result.requested) tracks could not be removed. \(tail)"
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
    /// The tracks now gone, including those the server said were already gone.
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

    /// Requests never sent because the run was stopped or ran out of time.
    public var skipped: Int { requested - deletedIDs.count - failures.count }

    /// A sign-in problem outranks the rest, since it is the one the person must act on.
    public var dominantFailure: RequestFailure? {
        failures.values.first { $0 == .refused(.unauthorized) }
            ?? failures.min { $0.key < $1.key }?.value
    }
}
