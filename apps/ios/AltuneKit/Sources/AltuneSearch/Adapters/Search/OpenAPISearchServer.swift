import AltuneAPI
import AltuneShared

struct OpenAPISearchServer: SearchServer {
    static let suggestionLimit = 8
    static let historyLimit = 20

    let api: SearchAPI

    func search(_ request: SearchRequest) async throws(RequestFailure) -> SearchPage {
        let kinds = request.kinds.map { WireMapping.name($0).rawValue }.joined(separator: ",")
        let query = Operations.GetV1DiscoverySearch.Input.Query(
            kinds: kinds.isEmpty ? nil : kinds,
            limit: request.limit,
            offset: request.offset > 0 ? request.offset : nil,
            q: request.query.text,
            saveHistory: "false",
            searchId: request.searchID?.value
        )
        let wire = try await api.call {
            try await api.client.getV1DiscoverySearch(.init(query: query)).ok.body.json
        }
        return WireMapping.page(wire)
    }

    func suggest(_ query: Query) async throws(RequestFailure) -> [Suggestion] {
        let input = Operations.GetV1DiscoverySuggest.Input(
            query: .init(limit: Self.suggestionLimit, q: query.text)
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

    func record(query: Query, _ writing: Writing) async throws(RequestFailure) {
        let input = Operations.PostV1DiscoverySearchHistory.Input(
            body: .json(.init(query: query.text))
        )
        _ = try await api.call {
            try await api.client.postV1DiscoverySearchHistory(input).noContent
        }
    }

    func clearHistory(_ writing: Writing) async throws(RequestFailure) {
        _ = try await api.call {
            try await api.client.deleteV1DiscoverySearchHistory(.init()).noContent
        }
    }

    func unreleased(matching query: Query) async throws(RequestFailure) -> [UnreleasedHit] {
        let input = Operations.GetV1DiscoveryUnreleasedSearch.Input(query: .init(q: query.text))
        let wire = try await api.call {
            try await api.client.getV1DiscoveryUnreleasedSearch(input).ok.body.json
        }
        return wire.items.map { WireMapping.unreleased($0) }
    }
}
