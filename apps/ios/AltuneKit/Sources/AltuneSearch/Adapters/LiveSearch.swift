import AltuneAPI
import AltuneShared
import Foundation
import OpenAPIRuntime

public enum LiveSearch {
    package static func servers(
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
            search: OpenAPISearchServer(api: api),
            detail: OpenAPIDetailServer(api: api),
            favorites: OpenAPIFavoritesServer(api: api),
            library: OpenAPILibraryServer(api: api)
        )
    }

    public static func feature(
        serverURL: URL,
        transport: any ClientTransport,
        tokens: any AccessTokenSource,
        playback: any PlaybackPort,
        clock: any WallClock,
        signals: SearchSignals = .silent
    ) -> SearchFeature {
        SearchFeature(
            servers: servers(serverURL: serverURL, transport: transport, tokens: tokens),
            playback: playback,
            clock: clock,
            signals: signals,
            makeEventID: { UUID().uuidString }
        )
    }
}
