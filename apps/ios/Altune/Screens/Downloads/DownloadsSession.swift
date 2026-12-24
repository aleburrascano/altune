import AltuneDownload
import AltunePlayerWiring
import SwiftUI

private struct DownloadsSession: ViewModifier {
    @Environment(\.downloads) private var downloads
    @Environment(\.acquisitions) private var acquisitions
    @Environment(\.scenePhase) private var scenePhase

    private var spoken: String? {
        BarDisplay(downloads?.store.state.items ?? [])?.spokenSummary
    }

    func body(content: Content) -> some View {
        content
            .onChange(of: spoken) { _, text in
                if let text { AccessibilityNotification.Announcement(text).post() }
            }
            .onAppear {
                if scenePhase != .background { downloads?.connect() }
            }
            .onDisappear {
                downloads?.disconnect()
                acquisitions?.clear()
            }
            .onChange(of: scenePhase) { _, phase in
                switch phase {
                case .background: downloads?.pause()
                case .active: downloads?.resume()
                case .inactive: break
                @unknown default: break
                }
            }
    }
}

extension View {
    func downloadsSession() -> some View {
        modifier(DownloadsSession())
    }
}
