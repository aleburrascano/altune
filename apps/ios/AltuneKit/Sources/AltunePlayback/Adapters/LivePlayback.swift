import AltuneAPI
import AltuneShared
import Foundation
import OpenAPIRuntime

public enum LivePlayback {
    public static func servers(
        serverURL: URL,
        transport: any ClientTransport,
        tokens: any AccessTokenSource,
        playStarts: any PlayStartSink
    ) -> PlaybackServers {
        let sourceTap = QueueSourceTap()
        let client = Client(
            serverURL: serverURL,
            transport: transport,
            middlewares: [
                AccessTokenMiddleware(tokens: tokens),
                RefusalMiddleware(),
                EnumFallbackMiddleware(rulesByOperation: EnumRules.byOperation),
                QueueSourceMiddleware(tap: sourceTap),
            ]
        )
        let api = PlaybackAPI(client: client)
        return PlaybackServers(
            urls: OpenAPIAudioURLServer(api: api),
            queueState: OpenAPIQueueStateServer(api: api, sourceTap: sourceTap),
            recovery: OpenAPIAudioRecoveryServer(api: api),
            lyrics: OpenAPILyricsServer(api: api),
            playStarts: playStarts
        )
    }
}
