import AltuneAPI
import AltuneShared
import Foundation
import OpenAPIRuntime

public struct TelemetryHost: Sendable {
    public let store: any OutboxStore
    public let log: any TelemetryLog
    public let clock: any WallClock
    public let monotonic: any MonotonicClock
    public let entropy: any TelemetryEntropy

    public init(
        store: any OutboxStore,
        log: any TelemetryLog,
        clock: any WallClock = SystemWallClock(),
        monotonic: any MonotonicClock = SystemMonotonicClock(),
        entropy: any TelemetryEntropy = SystemEntropy()
    ) {
        self.store = store
        self.log = log
        self.clock = clock
        self.monotonic = monotonic
        self.entropy = entropy
    }
}

public enum LiveTelemetry {
    public static func make(
        serverURL: URL,
        transport: any ClientTransport,
        tokens: any AccessTokenSource,
        appVersion: String,
        host: TelemetryHost
    ) -> Telemetry {
        let client = Client.forServer(
            at: serverURL,
            transport: transport,
            middlewares: [
                AccessTokenMiddleware(tokens: tokens),
                RefusalMiddleware(),
                EnumFallbackMiddleware(rulesByOperation: EnumRules.byOperation),
            ]
        )
        return Telemetry(
            clock: host.clock,
            monotonic: host.monotonic,
            entropy: host.entropy,
            sender: OpenAPIEventSender(
                client: client, tokens: tokens,
                openPoster: OpenEventPoster(
                    transport: transport, serverURL: serverURL, appVersion: appVersion)),
            store: host.store,
            log: host.log,
            appVersion: appVersion
        )
    }
}
