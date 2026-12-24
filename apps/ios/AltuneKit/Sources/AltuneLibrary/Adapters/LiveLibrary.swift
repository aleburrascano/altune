import AltuneAPI
import AltuneShared
import Foundation
import OpenAPIRuntime

public enum LiveLibrary {
    public static func servers(
        serverURL: URL,
        transport: any ClientTransport,
        tokens: any AccessTokenSource
    ) -> LibraryServers {
        let client = Client.forServer(
            at: serverURL,
            transport: transport,
            middlewares: [
                AccessTokenMiddleware(tokens: tokens),
                RefusalMiddleware(),
                EnumFallbackMiddleware(rulesByOperation: EnumRules.byOperation),
            ]
        )
        let api = LibraryAPI(client: client)
        return LibraryServers(
            library: OpenAPILibraryServer(api: api),
            playlists: OpenAPIPlaylistsServer(api: api),
            maintenance: OpenAPIMaintenanceServer(api: api)
        )
    }

    public static func feature(
        serverURL: URL,
        transport: any ClientTransport,
        tokens: any AccessTokenSource,
        downloads: any LibraryDownloads,
        clock: any WallClock,
        playback: any LibraryPlayback = NoLibraryPlayback(),
        signals: LibrarySignals = .silent,
        newKey: @escaping @Sendable () -> String = { UUID().uuidString }
    ) -> LibraryFeature {
        LibraryFeature(
            servers: servers(serverURL: serverURL, transport: transport, tokens: tokens),
            downloads: downloads,
            clock: clock,
            newKey: newKey,
            playback: playback,
            signals: signals
        )
    }
}
