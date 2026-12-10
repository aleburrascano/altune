import SwiftUI

struct LibraryScreen: View {
    var body: some View {
        ScreenScaffold(title: "Library") {
            EmptyStateView(
                systemImage: "books.vertical",
                title: "Your library is empty",
                message: "Tracks, albums and playlists you add will be listed here."
            )
        }
    }
}
