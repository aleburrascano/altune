import Foundation

public struct EnrichmentLookup: Equatable, Sendable {
    public let kind: HitKind
    public let title: String
    public let subtitle: String?
    public let mbid: String?

    public init(kind: HitKind, title: String, subtitle: String?, mbid: String?) {
        self.kind = kind
        self.title = title
        self.subtitle = subtitle
        self.mbid = mbid
    }

    public init?(hit: Hit) {
        guard hit.kind == .track || hit.kind == .album,
            !hit.title.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        else { return nil }
        self.init(kind: hit.kind, title: hit.title, subtitle: hit.subtitle, mbid: hit.mbid)
    }
}

/// What MusicBrainz and Deezer add to a result. The year is MusicBrainz's, else the result's; the
/// guests are the result's own, else Deezer's. Nothing is parsed out of a title.
public struct Enrichment: Equatable, Sendable {
    public static let none = Enrichment(releaseYear: nil, deezerGuests: [])

    public let releaseYear: Int?
    public let deezerGuests: [String]

    public init(releaseYear: Int?, deezerGuests: [String]) {
        self.releaseYear = releaseYear
        self.deezerGuests = deezerGuests
    }

    public func year(of hit: Hit) -> Int? {
        releaseYear ?? hit.year
    }

    public func guests(of hit: Hit) -> [String] {
        hit.featuredArtists.isEmpty ? deezerGuests : hit.featuredArtists
    }
}

extension Hit {
    public func facts(enrichment: Enrichment) -> [FactValue] {
        var facts: [FactValue] = []
        let guests = enrichment.guests(of: self)
        if let album { facts.append(FactValue(label: "Album", value: album)) }
        if let year = enrichment.year(of: self) {
            facts.append(FactValue(label: "Year", value: String(year)))
        }
        if let durationSeconds {
            facts.append(
                FactValue(label: "Length", value: Format.duration(seconds: durationSeconds)))
        }
        if let genre { facts.append(FactValue(label: "Genre", value: genre)) }
        if !guests.isEmpty {
            facts.append(FactValue(label: "Featuring", value: guests.joined(separator: ", ")))
        }
        return facts
    }

    public func line(enrichment: Enrichment) -> String {
        line(guests: enrichment.guests(of: self), year: enrichment.year(of: self))
    }
}

public struct WrongAlbumReport: Equatable, Sendable {
    public let eventID: String
    public let occurredAt: Date
    public let kind: HitKind
    public let title: String
    public let subtitle: String?
    public let album: String?
    public let resultSignature: String?

    public init(eventID: String, occurredAt: Date, hit: Hit) {
        self.eventID = eventID
        self.occurredAt = occurredAt
        kind = hit.kind
        title = hit.title
        subtitle = hit.subtitle
        album = hit.album
        resultSignature = hit.resultSignature
    }
}
