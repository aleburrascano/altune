import SwiftUI

struct DiscoverScreen: View {
    var body: some View {
        ScreenScaffold(title: "Discover") {
            EmptyStateView(
                systemImage: "magnifyingglass",
                title: "Search for music",
                message: "Find tracks, albums and artists to play or save."
            )
        }
    }
}
