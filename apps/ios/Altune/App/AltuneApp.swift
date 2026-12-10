import SwiftUI

@main
struct AltuneApp: App {
    @State private var services = AppComposition.makeServices(
        environment: ProcessInfo.processInfo.environment
    )
    @Environment(\.scenePhase) private var scenePhase

    init() {
        FontRegistry.registerBundledFonts()
    }

    var body: some Scene {
        WindowGroup {
            RootView(
                model: services.authModel, search: services.search, library: services.library
            )
            .environment(services.player)
            .environment(services.lyrics)
            .environment(services.presentation)
            .environment(\.telemetry, services.telemetry.recorder)
            .preferredColorScheme(
                AppComposition.colorScheme(environment: ProcessInfo.processInfo.environment)
                    ?? services.appearance.preference.colorScheme
            )
            .themed()
            .environment(\.appearance, services.appearance)
            .environment(\.downloads, services.downloads)
            .environment(\.libraryInvalidator, services.libraryInvalidator)
            .task {
                await services.authModel.start(
                    opening: AppComposition.launchLink(
                        environment: ProcessInfo.processInfo.environment)
                )
            }
            .onOpenURL { url in Task { await services.authModel.handle(url: url) } }
            .onChange(of: services.authModel.phase, initial: true) { _, phase in
                services.session?.phaseChanged(to: phase)
            }
            .onChange(of: scenePhase) { _, phase in
                switch phase {
                case .background: services.session?.sceneEnteredBackground()
                case .active: services.session?.sceneBecameActive()
                default: break
                }
            }
        }
    }
}
