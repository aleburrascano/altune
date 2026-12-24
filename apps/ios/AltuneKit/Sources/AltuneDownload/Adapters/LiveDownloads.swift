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

        package func client(warn: @escaping @Sendable (String) -> Void) -> any APIProtocol {
            Client.forServer(
                at: url,
                transport: transport,
                middlewares: [
                    AccessTokenMiddleware(tokens: tokens),
                    RefusalMiddleware(),
                    EnumFallbackMiddleware(rulesByOperation: EnumRules.byOperation)
                        .reporting(warn),
                ])
        }
    }

    #if !canImport(FoundationNetworking)
        public struct Device: Sendable {
            let session: URLSession
            let clock: any WallClock
            let timers: any Timers
            let warn: @Sendable (String) -> Void

            public init(
                session: URLSession,
                clock: any WallClock,
                timers: any Timers,
                warn: @escaping @Sendable (String) -> Void
            ) {
                self.session = session
                self.clock = clock
                self.timers = timers
                self.warn = warn
            }
        }

        @MainActor
        public static func service(
            _ server: Server, on device: Device, hooks: DownloadHooks
        ) -> DownloadsService {
            DownloadsService(
                DownloadsService.Dependencies(
                    stream: EventStream.Dependencies(
                        opener: URLSessionStreamOpener(
                            serverURL: server.url, tokens: server.tokens, session: device.session),
                        timers: device.timers,
                        random: { Double.random(in: 0..<1) },
                        now: { [clock = device.clock] in clock.now() }),
                    acquisition: OpenAPIAcquisition(
                        client: server.client(warn: device.warn), warn: device.warn),
                    hooks: hooks,
                    warn: device.warn))
        }
    #endif
}
