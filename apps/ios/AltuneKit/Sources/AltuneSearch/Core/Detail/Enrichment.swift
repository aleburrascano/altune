import AltuneStrings
import Foundation

public struct EnrichmentLookup: Equatable, Sendable {
    public let kind: HitKind
    public let title: String
    public let subtitle: String?
    package let mbid: String?

    package init(kind: HitKind, title: String, subtitle: String?, mbid: String?) {
        self.kind = kind
        self.title = title
        self.subtitle = subtitle
        self.mbid = mbid
    }

    package init?(hit: Hit) {
        guard hit.kind == .track || hit.kind == .album,
            !hit.title.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        else { return nil }
        self.init(kind: hit.kind, title: hit.title, subtitle: hit.subtitle, mbid: hit.mbid)
    }
}

public struct Enrichment: Equatable, Sendable {
    public static let none = Enrichment(releaseYear: nil, lookedUpGuests: [])

    package let releaseYear: Int?
    package let lookedUpGuests: [String]

    package init(releaseYear: Int?, lookedUpGuests: [String]) {
        self.releaseYear = releaseYear
        self.lookedUpGuests = lookedUpGuests
    }

    public func year(of hit: Hit) -> Int? {
        releaseYear ?? hit.year
    }

    public func guests(of hit: Hit) -> [String] {
        hit.featuredArtists.isEmpty ? lookedUpGuests : hit.featuredArtists
    }
}

extension Hit {
    public func facts(enrichment: Enrichment) -> [FactValue] {
        var facts: [FactValue] = []
        let guests = enrichment.guests(of: self)
        if let album {
            facts.append(FactValue(label: Strings.Search.Fact.Album.title, value: album))
        }
        if let year = enrichment.year(of: self) {
            facts.append(FactValue(label: Strings.Search.Fact.Year.title, value: String(year)))
        }
        if let durationSeconds {
            facts.append(
                FactValue(
                    label: Strings.Search.Fact.Length.title,
                    value: Format.duration(seconds: durationSeconds)))
        }
        if let genre {
            facts.append(FactValue(label: Strings.Search.Fact.Genre.title, value: genre))
        }
        if !guests.isEmpty {
            facts.append(
                FactValue(
                    label: Strings.Library.Featuring.title, value: Format.names(guests),
                    links: guests))
        }
        return facts
    }

    public func line(enrichment: Enrichment) -> String {
        line(guests: enrichment.guests(of: self), year: enrichment.year(of: self))
    }
}

public struct WrongAlbumReport: Equatable, Sendable {
    package let eventID: EventID
    package let occurredAt: Date
    public let kind: HitKind
    public let provider: String?
    package let externalID: ExternalID?
    public let resultSignature: ResultSignature?

    package init(eventID: EventID, occurredAt: Date, hit: Hit) {
        self.eventID = eventID
        self.occurredAt = occurredAt
        kind = hit.kind
        provider = hit.sources.first?.provider
        externalID = hit.sources.first?.externalID
        resultSignature = hit.resultSignature
    }
}
