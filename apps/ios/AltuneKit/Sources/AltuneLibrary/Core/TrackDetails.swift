import AltuneStrings
import Foundation

public struct DetailRow: Equatable, Sendable, Identifiable {
    public let id: String
    public let label: String
    public let value: String

    public init(id: String, label: String, value: String) {
        self.id = id
        self.label = label
        self.value = value
    }
}

public enum TrackDetails {
    public static func rows(for track: LibraryEntry, in zone: TimeZone = .current) -> [DetailRow] {
        var rows: [DetailRow] = []
        if let album = track.album {
            rows.append(
                DetailRow(
                    id: "album", label: Strings.Library.Track.Details.Album.title, value: album)
            )
        }
        if let added = track.addedAt {
            rows.append(
                DetailRow(
                    id: "added", label: Strings.Library.Track.Details.Added.title,
                    value: LibraryFormat.day(added, in: zone)))
        }
        return rows
    }

    public static func rows(for facts: TrackFacts, in zone: TimeZone = .current) -> [DetailRow] {
        var rows = [
            DetailRow(
                id: "downloaded", label: Strings.Library.Track.Details.Downloaded.title,
                value: LibraryFormat.day(facts.completedAt, in: zone))
        ]
        if let length = length(measured: facts.measuredSeconds, target: facts.targetSeconds) {
            rows.append(
                DetailRow(
                    id: "length", label: Strings.Library.Track.Details.Length.title, value: length))
        }
        if let codec = facts.codec, !codec.isEmpty {
            rows.append(
                DetailRow(
                    id: "codec", label: Strings.Library.Track.Details.Codec.title, value: codec))
        }
        if let kbps = facts.kbps {
            rows.append(
                DetailRow(
                    id: "bitrate", label: Strings.Library.Track.Details.Bitrate.title,
                    value: Strings.Library.Track.Details.Bitrate.body(kbps: kbps)))
        }
        if let bytes = facts.storedBytes {
            rows.append(
                DetailRow(
                    id: "size", label: Strings.Library.Track.Details.Size.title,
                    value: LibraryFormat.size(bytes)))
        }
        return rows
    }

    public static func title(_ track: LibraryEntry) -> String {
        "\(track.title) \u{2014} \(track.artist)"
    }

    private static func length(measured: Double?, target: Double?) -> String? {
        if let measured, let target {
            return Strings.Library.Track.Details.Length.body(
                measured: LibraryFormat.duration(measured),
                expected: LibraryFormat.duration(target))
        }
        return (measured ?? target).map(LibraryFormat.duration)
    }
}
