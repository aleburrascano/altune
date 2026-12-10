import AltuneDownload
import SwiftUI

/// Keeps the event stream open exactly while a person is signed in and the app is in front: it
/// connects when the signed-in shell appears, pauses in the background and resumes from the last
/// frame seen on return, and disconnects (clearing the bar) when the shell goes away at sign-out.
private struct DownloadsSession: ViewModifier {
    @Environment(\.downloads) private var downloads
    @Environment(\.scenePhase) private var scenePhase

    /// What the bar says now, or nil while nothing is followed. Announced here, once, because
    /// every tab draws its own bar.
    private var spoken: String? {
        guard let items = downloads?.store.state.lifecycle.items, !items.isEmpty else { return nil }
        let display = BarDisplay(items)
        return "\(display.heading). \(display.label)"
    }

    func body(content: Content) -> some View {
        content
            .onChange(of: spoken) { _, text in
                if let text { AccessibilityNotification.Announcement(text).post() }
            }
            .onAppear {
                if scenePhase != .background { downloads?.connect() }
            }
            .onDisappear { downloads?.disconnect() }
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
