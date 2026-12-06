import AltuneAuth
import AltuneNetworking
import AltuneShared
import SwiftUI

@main
struct AltuneApp: App {
    @State private var authModel = AltuneApp.makeAuthModel()

    var body: some Scene {
        WindowGroup {
            RootView(model: authModel)
                .themed()
                .task { await authModel.start() }
        }
    }

    private static func makeAuthModel() -> AuthModel {
        let baseURL = AppConfig.apiBaseURL(environment: ProcessInfo.processInfo.environment)
        let server = OpenAPIAuthServer(serverURL: baseURL, transport: AuthTransport.makeTransport())
        let service = AuthService(
            server: server,
            store: KeychainSessionStore(),
            clock: SystemWallClock()
        )
        return AuthModel(service: service)
    }
}
