import SwiftUI

extension View {
    func appEnvironment(_ services: AppServices) -> some View {
        environment(services.player)
            .environment(services.lyrics)
            .environment(services.presentation)
            .environment(\.telemetry, services.telemetry.recorder)
            .themed()
            .environment(\.appearance, services.appearance)
            .environment(\.downloads, services.downloads)
            .environment(\.libraryInvalidator, services.libraryInvalidator)
            .environment(\.offline, services.offline)
    }
}
