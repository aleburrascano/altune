import AltuneAPI
import AltuneShared
import Foundation
import OpenAPIRuntime

public enum LiveDownloads {
    public struct Server: Sendable {
        let url: URL
        let transport: any ClientTransport
        let tokens: any AccessTokenSource

        public init(
            url: URL, transport: any ClientTransport, tokens: any AccessTokenSource
        ) {
            self.url = url
            self.transport = transport
            self.tokens = tokens
        }

        package var client: any APIProtocol {
            Client.forServer(
                at: url,
                transport: transport,
                middlewares: [
                    AccessTokenMiddleware(tokens: tokens),
                    RefusalMiddleware(),
                    EnumFallbackMiddleware(rulesByOperation: EnumRules.byOperation),
                ])
        }
    }

    #if !canImport(FoundationNetworking)
        @MainActor
        public static func service(
            _ server: Server,
            hooks: DownloadHooks,
            warn: @escaping @Sendable (String) -> Void
        ) -> DownloadsService {
            DownloadsService(
                DownloadsService.Dependencies(
                    stream: EventStream.Dependencies(
                        opener: URLSessionStreamOpener(
                            serverURL: server.url, tokens: server.tokens, session: .shared),
                        timers: SystemTimers(),
                        random: { Double.random(in: 0..<1) },
                        now: { Date() }),
                    acquisition: OpenAPIAcquisition(client: server.client, warn: warn),
                    hooks: hooks,
                    warn: warn))
        }
    #endif
}
