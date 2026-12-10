import AltuneAPI
import AltuneShared
import Foundation
import OpenAPIRuntime

public enum LivePlayback {
    /// The servers on one generated client. `playStarts` is where finished play starts go (the
    /// telemetry module's sink), since this module does not own the event outbox.
    public static func servers(
        serverURL: URL,
        transport: any ClientTransport,
        tokens: any AccessTokenSource,
        playStarts: any PlayStartSink
    ) -> PlaybackServers {
        let client = Client(
            serverURL: serverURL,
            transport: transport,
            middlewares: [
                AccessTokenMiddleware(tokens: tokens),
                RefusalMiddleware(),
                EnumFallbackMiddleware(rulesByOperation: EnumRules.byOperation),
            ]
        )
        let api = PlaybackAPI(client: client)
        return PlaybackServers(
            urls: OpenAPIAudioURLServer(api: api),
            queueState: OpenAPIQueueStateServer(api: api),
            recovery: OpenAPIAudioRecoveryServer(api: api),
            lyrics: OpenAPILyricsServer(api: api),
            playStarts: playStarts
        )
    }
}
