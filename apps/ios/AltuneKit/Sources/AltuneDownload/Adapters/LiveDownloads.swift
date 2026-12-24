import AltuneAPI
import AltuneShared
import Foundation
import OpenAPIRuntime

public enum LiveDownloads {
    public static func client(
        serverURL: URL,
        transport: any ClientTransport,
        tokens: any AccessTokenSource
    ) -> any APIProtocol {
        Client.forServer(
            at: serverURL,
            transport: transport,
            middlewares: [
                AccessTokenMiddleware(tokens: tokens),
                RefusalMiddleware(),
                EnumFallbackMiddleware(rulesByOperation: EnumRules.byOperation),
            ])
    }
}
