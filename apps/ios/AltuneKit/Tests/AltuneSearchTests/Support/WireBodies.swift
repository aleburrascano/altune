import AltuneAPI
import Foundation

typealias Schema = Components.Schemas

enum WireBody {
    static func encoded(_ value: some Encodable) -> String {
        let encoder = JSONEncoder()
        encoder.dateEncodingStrategy = .iso8601
        encoder.outputFormatting = .sortedKeys
        guard let data = try? encoder.encode(value) else { return "" }
        return String(bytes: data, encoding: .utf8) ?? ""
    }

    static func hit(
        kind: Schema.ResultKindName = .track,
        id: String = "9",
        _ fill: (inout Schema.SearchResultDTO) -> Void = { _ in }
    ) -> Schema.SearchResultDTO {
        var hit = Schema.SearchResultDTO(
            confidence: .high,
            extras: .init(),
            favoriteKey: "fav-\(id)",
            identityKey: "identity-\(id)",
            imageUrl: "https://img.altune.test/\(id).jpg",
            kind: kind,
            resultSignature: "sig",
            sources: [.init(externalId: id, provider: .deezer, url: "https://x.test/\(id)")],
            subtitle: "Daft Punk",
            title: "One More Time"
        )
        fill(&hit)
        return hit
    }

    static func found(
        kind: Schema.ResultKindName = .track,
        id: String = "9",
        _ fill: (inout Schema.FoundItemDTO) -> Void = { _ in }
    ) -> Schema.FoundItemDTO {
        var item = Schema.FoundItemDTO(
            artists: ["Daft Punk"],
            explicit: false,
            favoriteKey: "fav-\(id)",
            identityKey: "identity-\(id)",
            imageUrl: "https://img.altune.test/\(id).jpg",
            kind: kind,
            sources: [.init(externalId: id, provider: .youtube, url: "https://x.test/\(id)")],
            title: "One More Time"
        )
        fill(&item)
        return item
    }

    static func find(
        top: Schema.FoundItemDTO? = nil,
        _ sections: [Schema.FindSectionDTO] = [],
        searchID: String = "s1"
    ) -> Schema.FindResponse {
        Schema.FindResponse(query: "daft", searchId: searchID, sections: sections, topResult: top)
    }

    static func foundSection(
        kind: Schema.ResultKindName,
        items: [Schema.FoundItemDTO],
        hasMore: Bool = false
    ) -> Schema.FindSectionDTO {
        Schema.FindSectionDTO(hasMore: hasMore, items: items, kind: kind)
    }

    static func page(
        _ results: [Schema.SearchResultDTO],
        _ fill: (inout Schema.DiscoverySearchResponse) -> Void = { _ in }
    ) -> Schema.DiscoverySearchResponse {
        var page = Schema.DiscoverySearchResponse(
            cache: .init(hit: false),
            hasMore: false,
            offset: 0,
            partial: false,
            providers: [],
            query: "daft",
            queryNorm: "daft",
            results: results,
            searchId: "s1",
            sections: [],
            total: results.count
        )
        fill(&page)
        return page
    }

    static func section(
        kind: Schema.ResultKindName,
        items: [Schema.SearchResultDTO],
        hasMore: Bool = false
    ) -> Schema.ResultSectionDTO {
        Schema.ResultSectionDTO(hasMore: hasMore, items: items, kind: kind)
    }

    static func content(
        status: Schema.ProviderStatusName = .ok,
        items: [Schema.SearchResultDTO]
    ) -> Schema.ContentFetchResponseDTO {
        Schema.ContentFetchResponseDTO(
            items: items, partial: false, providerName: .deezer, status: status)
    }

    static func artistContent(
        topTracks: Schema.ContentFetchResponseDTO,
        albums: Schema.ContentFetchResponseDTO
    ) -> Schema.ArtistContentResponseDTO {
        Schema.ArtistContentResponseDTO(albums: albums, topTracks: topTracks)
    }

    static func track(
        status: Schema.AcquisitionStatusName = .ready,
        id: String = "u1"
    ) -> Schema.TrackDTO {
        Schema.TrackDTO(
            acquisitionStatus: status,
            addedAt: Date(timeIntervalSince1970: 1_767_225_600),
            artist: "Daft Punk",
            durationSeconds: 245.5,
            id: id,
            identityKey: "k",
            title: "Song"
        )
    }

    static func tracks(_ items: [Schema.TrackDTO]) -> Schema.ListTracksResponse {
        Schema.ListTracksResponse(
            hasMore: false, items: items, limit: 100, offset: 0, total: items.count)
    }

    static func musicBrainz(year: Int, hasContent: Bool = true) -> Schema.EnrichmentResponseDTO {
        Schema.EnrichmentResponseDTO(
            artworkUrl: "",
            degraded: false,
            genres: [],
            hasContent: hasContent,
            mbid: "mb-1",
            primaryType: "",
            rating: 0,
            ratingVotes: 0,
            secondaryTypes: [],
            year: year
        )
    }

    static func deezer(
        guests: [String],
        hasContent: Bool = true
    ) -> Schema.DeezerEnrichmentResponseDTO {
        Schema.DeezerEnrichmentResponseDTO(
            bpm: 0,
            degraded: false,
            explicit: false,
            featuredArtists: guests.map { .init(name: $0, role: .featured) },
            gain: 0,
            genres: [],
            hasContent: hasContent,
            label: "",
            recordType: ._empty_,
            upc: ""
        )
    }

    static let versions: [Schema.UnreleasedVersionDTO] = [
        .init(extras: .init(), title: "v1"),
        .init(extras: .init(), label: "Snippet", quality: "Low", title: "v2"),
    ]

    static func unreleased(
        identity: String = "leak-1", title: String = "Leak"
    ) -> Schema.UnreleasedItemDTO {
        Schema.UnreleasedItemDTO(
            audioLinks: [],
            bestVersionTitle: "Leak",
            extras: .init(),
            identityKey: identity,
            offStreaming: true,
            openHost: "open.test",
            openUrl: "https://open.test/leak",
            quality: "Lossless",
            qualityRank: 0,
            releaseDate: "2027-01-01",
            title: title,
            versions: versions
        )
    }

    static func artistUnreleased(
        _ items: [Schema.UnreleasedItemDTO],
        pending: Bool
    ) -> Schema.UnreleasedResponseDTO {
        Schema.UnreleasedResponseDTO(items: items, pending: pending)
    }

    static func unreleasedFound(
        openURL: String = "https://open.test/leak"
    ) -> Schema.UnreleasedSearchItemDTO {
        Schema.UnreleasedSearchItemDTO(
            artist: .init(externalId: "7", name: "Daft Punk", provider: .genius),
            audioLinks: [],
            bestVersionTitle: "Leak",
            extras: .init(),
            identityKey: "leak-1",
            offStreaming: true,
            openHost: "open.test",
            openUrl: openURL,
            quality: "Lossless",
            qualityRank: 0,
            releaseDate: "2027-01-01",
            title: "Leak",
            versions: versions
        )
    }

    static func unreleasedSearch(
        _ items: [Schema.UnreleasedSearchItemDTO]
    ) -> Schema.UnreleasedSearchResponseDTO {
        Schema.UnreleasedSearchResponseDTO(items: items)
    }

    static func favorite(
        key: String,
        title: String,
        _ fill: (inout Schema.FavoriteDTO) -> Void = { _ in }
    ) -> Schema.FavoriteDTO {
        var favorite = Schema.FavoriteDTO(key: key, kind: .track, title: title)
        fill(&favorite)
        return favorite
    }

    static func favorites(_ items: [Schema.FavoriteDTO]) -> Schema.FavoritesResponse {
        Schema.FavoritesResponse(items: items, total: items.count)
    }

    static func history(_ queries: [String]) -> Schema.SearchHistoryResponse {
        Schema.SearchHistoryResponse(
            items: queries.map { .init(executedAt: "2026-12-01", query: $0, queryNorm: $0) },
            total: queries.count)
    }

    static func problem(status: Int) -> Schema.Problem {
        Schema.Problem(
            code: ._internal, detail: "no", status: status, title: "no", _type: "about:blank")
    }
}

struct UnknownWireValue {
    let field: String
    let known: String
    let unknown: String

    func swapped(in body: String) -> String {
        body.replacingOccurrences(
            of: "\"\(field)\":\"\(known)\"", with: "\"\(field)\":\"\(unknown)\"")
    }
}
