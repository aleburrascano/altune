import AltuneAPI
import AltuneShared

struct UnexpectedReply: Error {}

struct SearchAPI: Sendable {
    let client: any APIProtocol

    func call<Value>(_ operation: () async throws -> Value) async throws(RequestFailure) -> Value {
        do {
            return try await operation()
        } catch {
            throw RequestFailure(from: error)
        }
    }
}

struct OpenAPISearchServer: SearchServer {
    static let suggestionLimit = 8
    static let historyLimit = 20

    let api: SearchAPI

    func search(_ request: SearchRequest) async throws(RequestFailure) -> SearchPage {
        let kinds = request.kinds.map(\.rawValue).joined(separator: ",")
        let query = Operations.GetV1DiscoverySearch.Input.Query(
            kinds: kinds.isEmpty ? nil : kinds,
            limit: request.limit,
            offset: request.offset > 0 ? request.offset : nil,
            q: request.query,
            saveHistory: "false",
            searchId: request.searchID
        )
        let wire = try await api.call {
            try await api.client.getV1DiscoverySearch(.init(query: query)).ok.body.json
        }
        return WireMapping.page(wire)
    }

    func suggest(_ query: String) async throws(RequestFailure) -> [Suggestion] {
        let input = Operations.GetV1DiscoverySuggest.Input(
            query: .init(limit: Self.suggestionLimit, q: query)
        )
        let wire = try await api.call {
            try await api.client.getV1DiscoverySuggest(input).ok.body.json
        }
        return wire.suggestions.map {
            Suggestion(text: $0.text, kind: WireMapping.suggestionKind($0.kind))
        }
    }

    func history() async throws(RequestFailure) -> [HistoryEntry] {
        let input = Operations.GetV1DiscoverySearchHistory.Input(
            query: .init(limit: Self.historyLimit)
        )
        let wire = try await api.call {
            try await api.client.getV1DiscoverySearchHistory(input).ok.body.json
        }
        return wire.items.map { HistoryEntry(query: $0.query) }
    }

    func record(query: String) async throws(RequestFailure) {
        let input = Operations.PostV1DiscoverySearchHistory.Input(
            body: .json(.init(query: query))
        )
        _ = try await api.call {
            try await api.client.postV1DiscoverySearchHistory(input).noContent
        }
    }

    func clearHistory() async throws(RequestFailure) {
        _ = try await api.call {
            try await api.client.deleteV1DiscoverySearchHistory(.init()).noContent
        }
    }

    func unreleased(matching query: String) async throws(RequestFailure) -> [UnreleasedHit] {
        let input = Operations.GetV1DiscoveryUnreleasedSearch.Input(query: .init(q: query))
        let wire = try await api.call {
            try await api.client.getV1DiscoveryUnreleasedSearch(input).ok.body.json
        }
        return wire.items.map { WireMapping.unreleased($0) }
    }
}

struct OpenAPIFavoritesServer: FavoritesServer {
    let api: SearchAPI

    func list() async throws(RequestFailure) -> FavoriteList {
        let wire = try await api.call {
            try await api.client.getV1DiscoveryFavorites(.init()).ok.body.json
        }
        let entries = wire.items.map(WireMapping.favorite).filter { !$0.key.isEmpty }
        return FavoriteList(entries: entries, total: wire.total)
    }

    func add(_ ref: FavoriteRef) async throws(RequestFailure) -> FavoriteAddOutcome {
        let input = Operations.PutV1DiscoveryFavorites.Input(body: .json(Self.body(ref)))
        do throws(RequestFailure) {
            _ = try await api.call { try await api.client.putV1DiscoveryFavorites(input).ok }
            return .added
        } catch .refused(.conflict) {
            return .full
        }
    }

    func remove(_ ref: FavoriteRef) async throws(RequestFailure) {
        let input = Operations.DeleteV1DiscoveryFavorites.Input(body: .json(Self.body(ref)))
        _ = try await api.call { try await api.client.deleteV1DiscoveryFavorites(input).noContent }
    }

    private static func body(_ ref: FavoriteRef) -> Wire.FavoriteRequest {
        let source = wireSource(ref.source)
        return Wire.FavoriteRequest(
            externalId: source?.externalID,
            imageUrl: ref.imageURL?.absoluteString,
            kind: ref.wireKind,
            provider: source?.provider,
            subtitle: ref.subtitle ?? "",
            title: ref.title
        )
    }

    private static func wireSource(
        _ source: HitSource?
    ) -> (provider: Wire.Provider, externalID: String)? {
        guard let source, !source.externalID.isEmpty,
            let provider = Wire.Provider(rawValue: source.provider), provider != .unknown
        else { return nil }
        return (provider, source.externalID)
    }
}

struct OpenAPILibraryServer: LibraryServer {
    let api: SearchAPI

    func addTrack(_ track: NewTrack) async throws(RequestFailure) -> SavedTrack {
        let input = Operations.PostV1Tracks.Input(body: .json(Self.body(track)))
        let wire = try await api.call {
            let output = try await api.client.postV1Tracks(input)
            switch output {
            case .created(let created):
                return try created.body.json
            case .ok(let found):
                return try found.body.json
            case .badRequest, .unauthorized, .contentTooLarge, .tooManyRequests,
                .internalServerError, .serviceUnavailable, .undocumented:
                throw UnexpectedReply()
            }
        }
        return SavedTrack(id: wire.id, status: WireMapping.status(wire.acquisitionStatus))
    }

    func retryDownload(trackID: String) async throws(RequestFailure) -> RetryOutcome {
        let input = Operations.PostV1TracksTrackIdRetry.Input(path: .init(trackId: trackID))
        do throws(RequestFailure) {
            _ = try await api.call { try await api.client.postV1TracksTrackIdRetry(input).accepted }
            return .started
        } catch .refused(.conflict) {
            return .notFailed
        } catch .refused(.notFound) {
            return .gone
        }
    }

    private static func body(_ track: NewTrack) -> Wire.CreateTrackRequest {
        Wire.CreateTrackRequest(
            album: track.album,
            artist: track.artist,
            artworkUrl: track.artworkURL?.absoluteString,
            durationSeconds: track.durationSeconds.map(Double.init),
            explicit: track.explicit,
            featuredArtists: track.featuredArtists.map { .init(name: $0) },
            genre: track.genre,
            isrc: track.isrc,
            mbid: track.mbid,
            sources: track.sources.map { .init(externalId: $0.externalID, provider: $0.provider) },
            title: track.title,
            trackNumber: track.trackNumber,
            year: track.year
        )
    }
}
