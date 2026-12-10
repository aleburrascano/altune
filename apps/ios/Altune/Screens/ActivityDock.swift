import SwiftUI

struct ActivityDock: View {
    var body: some View {
        VStack(spacing: 0) {
            DownloadsBar()
            MiniPlayerView()
        }
    }
}
