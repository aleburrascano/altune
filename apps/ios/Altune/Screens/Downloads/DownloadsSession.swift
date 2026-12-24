import AltuneDownload
import AltunePlayerWiring
import SwiftUI

private struct DownloadsSession: ViewModifier {
    @Environment(\.downloads) private var downloads
    @Environment(\.acquisitions) private var acquisitions
    @Environment(\.scenePhase) private var scenePhase

    func body(content: Content) -> some View {
        let shown = downloads?.state
        let display = BarDisplay(shown?.items ?? [])
        content
            .onChange(of: display?.spokenSummary) { _, summary in
                if let summary { announce(summary) }
            }
            .onChange(of: shown) { older, newer in
                guard let older, let newer else { return }
                newer.announcements(since: older).forEach(announce)
            }
            .onChange(of: display?.namedTrackID, initial: true) { _, trackID in
                if let trackID { acquisitions?.barShowsName(trackID) }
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

    private func announce(_ words: String) {
        AccessibilityNotification.Announcement(words).post()
    }
}

extension View {
    func downloadsSession() -> some View {
        modifier(DownloadsSession())
    }
}
