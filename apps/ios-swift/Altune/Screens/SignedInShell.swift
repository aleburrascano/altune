import SwiftUI

struct SignedInShell: View {
    let email: String?
    let signOutMessage: String?
    let onSignOut: () -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        TabView {
            tab("Home") {
                EmptyStateView(
                    systemImage: "music.note.house",
                    title: "Nothing here yet",
                    message: "Music you play and save will show up on your home screen."
                )
            }
            .tabItem { Label("Home", systemImage: "house") }

            tab("Library") {
                EmptyStateView(
                    systemImage: "books.vertical",
                    title: "Your library is empty",
                    message: "Tracks, albums and playlists you add will be listed here."
                )
            }
            .tabItem { Label("Library", systemImage: "books.vertical") }

            tab("Account") {
                AccountView(email: email, message: signOutMessage, onSignOut: onSignOut)
            }
            .tabItem { Label("Account", systemImage: "person.crop.circle") }
        }
    }

    private func tab<Content: View>(
        _ title: String,
        @ViewBuilder content: () -> Content
    ) -> some View {
        NavigationStack {
            content()
                .background(palette.canvas)
                .navigationTitle(title)
                .navigationBarTitleDisplayMode(.inline)
        }
    }
}
