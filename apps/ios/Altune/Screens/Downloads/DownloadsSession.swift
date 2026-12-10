import SwiftUI

/// Keeps the event stream open exactly while a person is signed in and the app is in front: it
/// connects when the signed-in shell appears and on return to the foreground, and disconnects
/// (clearing the bar) when the shell goes away at sign-out and when the app is backgrounded.
private struct DownloadsSession: ViewModifier {
    @Environment(\.downloads) private var downloads
    @Environment(\.scenePhase) private var scenePhase

    func body(content: Content) -> some View {
        content
            .onAppear {
                if scenePhase != .background { downloads?.connect() }
            }
            .onDisappear { downloads?.disconnect() }
            .onChange(of: scenePhase) { _, phase in
                switch phase {
                case .background: downloads?.disconnect()
                case .active: downloads?.connect()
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
