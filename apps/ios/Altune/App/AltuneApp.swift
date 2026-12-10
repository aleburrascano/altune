import SwiftUI

@main
struct AltuneApp: App {
    @State private var services = AppComposition.makeServices(
        environment: ProcessInfo.processInfo.environment
    )

    init() {
        FontRegistry.registerBundledFonts()
    }

    var body: some Scene {
        WindowGroup {
            RootView(model: services.authModel, search: services.search)
                .preferredColorScheme(
                    AppComposition.colorScheme(environment: ProcessInfo.processInfo.environment)
                )
                .themed()
                .environment(\.downloads, services.downloads)
                .environment(\.libraryInvalidator, services.libraryInvalidator)
                .task {
                    await services.authModel.start(
                        opening: AppComposition.launchLink(
                            environment: ProcessInfo.processInfo.environment)
                    )
                }
                .onOpenURL { url in Task { await services.authModel.handle(url: url) } }
        }
    }
}
