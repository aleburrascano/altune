import SwiftUI

@main
struct AltuneApp: App {
    @State private var services = AppComposition.makeServices(
        environment: ProcessInfo.processInfo.environment
    )
    @Environment(\.scenePhase) private var scenePhase

    var body: some Scene {
        WindowGroup {
            RootView(
                model: services.authModel, search: services.search, library: services.library
            )
            .appEnvironment(services)
            .preferredColorScheme(
                AppComposition.colorScheme(environment: ProcessInfo.processInfo.environment)
                    ?? services.appearance.preference.colorScheme
            )
            .task {
                await services.authModel.start(
                    opening: AppComposition.launchLink(
                        environment: ProcessInfo.processInfo.environment)
                )
            }
            .onOpenURL { url in Task { await services.authModel.handle(url: url) } }
            .onAppear { services.lifecycle?.firstFrame() }
            .task {
                guard let lifecycle = services.lifecycle else { return }
                await LifecycleLoops.run(lifecycle)
            }
            .onChange(of: services.authModel.phase, initial: true) { _, phase in
                services.session?.phaseChanged(to: phase)
                services.offlineSession?.phaseChanged(to: phase)
                reportLifecycle(phase)
            }
            .onChange(of: scenePhase) { _, phase in
                switch phase {
                case .background:
                    services.lifecycle?.sceneBackgrounded()
                    services.session?.sceneEnteredBackground()
                case .active:
                    services.lifecycle?.sceneForegrounded()
                    services.session?.sceneBecameActive()
                    services.offlineSession?.sceneBecameActive()
                default: break
                }
            }
        }
    }

    private func reportLifecycle(_ phase: AuthModel.Phase) {
        guard let lifecycle = services.lifecycle else { return }
        switch phase {
        case .restoring: break
        case .signedIn:
            services.telemetry.afterOwnerChanges { lifecycle.signedIn(true) }
            lifecycle.usable()
        case .signedOut, .unavailable:
            lifecycle.signedIn(false)
            lifecycle.usable()
        }
    }
}
