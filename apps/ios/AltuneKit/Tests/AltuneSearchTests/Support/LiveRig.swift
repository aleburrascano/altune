import AltuneSearch
import Foundation

extension Rig {
    static let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    static func liveServers(_ transport: StubTransport, token: String? = "tok-1") -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: token))
    }

    static func readFirstPage(
        _ transport: StubTransport,
        _ request: SearchRequest = SearchRequest(query: "daft", limit: 20)
    ) async throws -> SearchPage {
        try await liveServers(transport).catalog.search.search(request)
    }
}
