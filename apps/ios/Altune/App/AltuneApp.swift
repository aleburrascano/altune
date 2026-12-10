import SwiftUI

@main
struct AltuneApp: App {
    @State private var authModel = AppComposition.makeAuthModel(
        environment: ProcessInfo.processInfo.environment
    )

    var body: some Scene {
        WindowGroup {
            RootView(model: authModel)
                .preferredColorScheme(
                    AppComposition.colorScheme(environment: ProcessInfo.processInfo.environment)
                )
                .themed()
                .task { await authModel.start() }
        }
    }
}
