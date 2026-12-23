import AltuneShared
import AltuneStrings

package struct EnrichmentLookup: Equatable, Sendable {
    let kind: HitKind
    package let title: String
    package var subtitle: String?
    package var mbid: MBID?

    package init(kind: HitKind, title: String, _ fill: (inout Self) -> Void = { _ in }) {
        self.kind = kind
        self.title = title
        fill(&self)
    }

    package func needsRead(after loaded: EnrichmentLookup?) -> Bool {
        self != loaded
    }

    package init?(hit: Hit) {
        guard hit.kind.hasEnrichment,
            !hit.title.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        else { return nil }
        self.init(kind: hit.kind, title: hit.title) { lookup in
            lookup.subtitle = hit.subtitle
            lookup.mbid = hit.mbid
        }
    }
}

extension HitKind {
    fileprivate var hasEnrichment: Bool {
        switch self {
        case .track, .album:
            return true
        case .artist, .playlist, .other:
            return false
        }
    }
}

public struct Enrichment: Equatable, Sendable {
    package static let none = Enrichment(releaseYear: nil, lookedUpGuests: [])

    let releaseYear: Int?
    let lookedUpGuests: [String]

    package init(releaseYear: Int?, lookedUpGuests: [String]) {
        self.releaseYear = releaseYear
        self.lookedUpGuests = lookedUpGuests
    }

    package static func read(
        year: Result<Int?, RequestFailure>, guests: Result<[String], RequestFailure>
    ) -> Enrichment? {
        guard !isCancelled(year), !isCancelled(guests) else { return nil }
        return Enrichment(releaseYear: try? year.get(), lookedUpGuests: (try? guests.get()) ?? [])
    }

    private static func isCancelled<Value>(_ read: Result<Value, RequestFailure>) -> Bool {
        guard case .failure(let failure) = read else { return false }
        return failure == .cancelled
    }

    func year(of hit: Hit) -> Int? {
        releaseYear ?? hit.year
    }

    package func guests(of hit: Hit) -> [String] {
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
                    value: DurationText.minutesAndSeconds(durationSeconds)))
        }
        if let genre {
            facts.append(FactValue(label: Strings.Search.Fact.Genre.title, value: genre))
        }
        if !guests.isEmpty {
            facts.append(
                FactValue(
                    label: Strings.Library.Featuring.title, value: NameList.joining(guests),
                    links: guests))
        }
        return facts
    }

    public func line(enrichment: Enrichment) -> String {
        line(guests: enrichment.guests(of: self), year: enrichment.year(of: self))
    }
}
