import AltuneAPI
import AltuneShared
import Foundation
import OpenAPIRuntime

public enum LiveSearch {
    public static func servers(
        serverURL: URL,
        transport: any ClientTransport,
        tokens: any AccessTokenSource
    ) -> SearchServers {
        let middlewares: [any ClientMiddleware] = [
            AccessTokenMiddleware(tokens: tokens),
            RefusalMiddleware(),
            EnumFallbackMiddleware(rulesByOperation: EnumRules.byOperation),
        ]
        let api = SearchAPI(
            client: Client.forServer(at: serverURL, transport: transport, middlewares: middlewares)
        )
        return SearchServers(
            catalog: CatalogServers(
                search: OpenAPISearchServer(api: api), detail: OpenAPIDetailServer(api: api)),
            collection: CollectionServers(
                favorites: OpenAPIFavoritesServer(api: api),
                library: OpenAPILibraryServer(api: api))
        )
    }
}
