import AltuneAPI
import Foundation

final class WireServer: @unchecked Sendable {
    private struct Stored {
        let kind: String
        let key: String
        let request: Schema.FavoriteRequest
    }

    private let lock = NSLock()
    private var favorites: [Stored] = []
    private var isFull = false
    private var refusal: Int?
    private var retryStatus = 202
    private var libraryTracks: [Schema.TrackDTO] = []

    func fillFavorites() { lock.withLock { isFull = true } }
    func refuse(with status: Int?) { lock.withLock { refusal = status } }
    func answerRetries(with status: Int) { lock.withLock { retryStatus = status } }
    func stockLibrary(_ ids: [String]) {
        lock.withLock { libraryTracks = ids.map { WireBody.track(id: $0) } }
    }

    func reply(_ sent: StubTransport.Sent) -> StubTransport.Reply {
        lock.withLock {
            if let refusal { return .wire(refusal, WireBody.problem(status: refusal)) }
            return route(sent)
        }
    }

    private func route(_ sent: StubTransport.Sent) -> StubTransport.Reply {
        switch (sent.method, sent.path) {
        case ("GET", "/v1/discovery/favorites"):
            return .wire(200, listed())
        case ("PUT", "/v1/discovery/favorites"):
            return add(sent.body)
        case ("DELETE", "/v1/discovery/favorites"):
            return remove(sent.body)
        case ("GET", "/v1/tracks"):
            return .wire(200, libraryPage(sent.query))
        case ("POST", "/v1/tracks"):
            return .wire(201, WireBody.track(status: .pending, id: "saved-1"))
        case ("POST", let path) where path.hasSuffix("/retry"):
            return retryStatus == 202
                ? .empty(202) : .wire(retryStatus, WireBody.problem(status: retryStatus))
        case ("GET", let path):
            return Self.emptyAnswer(path)
        default:
            return .empty(204)
        }
    }

    private func libraryPage(_ query: [String: String]) -> Schema.ListTracksResponse {
        let offset = min(Int(query["offset"] ?? "") ?? 0, libraryTracks.count)
        let limit = Int(query["limit"] ?? "") ?? 100
        let end = min(offset + limit, libraryTracks.count)
        return Schema.ListTracksResponse(
            hasMore: end < libraryTracks.count, items: Array(libraryTracks[offset..<end]),
            limit: limit, offset: offset, total: libraryTracks.count)
    }

    private static var emptyAnswers: [String: StubTransport.Reply] {
        [
            "/v1/discovery/search": .wire(200, WireBody.page([])),
            "/v1/discovery/suggest": .wire(200, Schema.SuggestResponse(suggestions: [])),
            "/v1/discovery/search-history": .wire(200, WireBody.history([])),
            "/v1/discovery/unreleased/search": .wire(200, WireBody.unreleasedSearch([])),
            "/v1/discovery/enrichment": .wire(
                200, WireBody.musicBrainz(year: 0, hasContent: false)),
            "/v1/discovery/enrichment/deezer": .wire(
                200, WireBody.deezer(guests: [], hasContent: false)),
        ]
    }

    private static var emptyAnswersBySuffix: [(String, StubTransport.Reply)] {
        [
            (
                "/content",
                .wire(
                    200,
                    WireBody.artistContent(
                        topTracks: WireBody.content(items: []), albums: WireBody.content(items: []))
                )
            ),
            ("/unreleased", .wire(200, WireBody.artistUnreleased([], pending: false))),
            ("/tracks", .wire(200, WireBody.content(items: []))),
            ("/related", .wire(200, WireBody.content(items: []))),
        ]
    }

    private static func emptyAnswer(_ path: String) -> StubTransport.Reply {
        emptyAnswers[path]
            ?? emptyAnswersBySuffix.first { path.hasSuffix($0.0) }?.1
            ?? .empty(204)
    }

    private func listed() -> Schema.FavoritesResponse {
        WireBody.favorites(
            favorites.map {
                Schema.FavoriteDTO(
                    externalId: $0.request.externalId, imageUrl: $0.request.imageUrl, key: $0.key,
                    kind: Schema.ResultKindName(rawValue: $0.kind) ?? .unknown,
                    provider: $0.request.provider, subtitle: $0.request.subtitle,
                    title: $0.request.title ?? "")
            })
    }

    private func add(_ body: String) -> StubTransport.Reply {
        guard let stored = Self.stored(body), Self.hasTitle(stored) else {
            return .wire(400, WireBody.problem(status: 400))
        }
        if let index = favorites.firstIndex(where: { Self.same($0, stored) }) {
            favorites[index] = stored
        } else if isFull {
            return .wire(409, WireBody.problem(status: 409))
        } else {
            favorites.insert(stored, at: 0)
        }
        return .wire(200, listed().items.first { $0.key == stored.key })
    }

    private func remove(_ body: String) -> StubTransport.Reply {
        guard let removed = Self.stored(body) else {
            return .wire(400, WireBody.problem(status: 400))
        }
        favorites.removeAll { Self.same($0, removed) }
        return .empty(204)
    }

    private static func stored(_ body: String) -> Stored? {
        guard
            let request = try? JSONDecoder().decode(
                Schema.FavoriteRequest.self, from: Data(body.utf8)),
            let kind = request.kind
        else { return nil }
        let title = normalized(request.title ?? "")
        let key = kind == "artist" ? title : normalized(request.subtitle ?? "") + "|" + title
        return Stored(kind: kind, key: key, request: request)
    }

    private static func hasTitle(_ stored: Stored) -> Bool {
        !normalized(stored.request.title ?? "").isEmpty
    }

    private static func same(_ left: Stored, _ right: Stored) -> Bool {
        left.kind == right.kind && left.key == right.key
    }

    private static func normalized(_ text: String) -> String {
        text.lowercased()
            .folding(options: .diacriticInsensitive, locale: nil)
            .components(separatedBy: .whitespaces)
            .filter { !$0.isEmpty }
            .joined(separator: " ")
    }
}
