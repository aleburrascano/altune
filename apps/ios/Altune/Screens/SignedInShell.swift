import SwiftUI

struct SignedInShell: View {
    let email: String?
    let signOutMessage: String?
    let onSignOut: () -> Void

    @Environment(\.palette) private var palette
    @State private var selection = AppTab.discover

    var body: some View {
        TabView(selection: $selection) {
            ForEach(AppTab.allCases, id: \.self) { tab in
                stack { screen(for: tab) }
                    .tabItem { Label(tab.title, systemImage: tab.systemImage) }
                    .tag(tab)
            }
        }
    }

    @ViewBuilder private func screen(for tab: AppTab) -> some View {
        switch tab {
        case .discover:
            DiscoverScreen()
        case .library:
            LibraryScreen()
        case .settings:
            SettingsScreen(email: email, signOutMessage: signOutMessage, onSignOut: onSignOut)
        }
    }

    private func stack<Content: View>(@ViewBuilder content: () -> Content) -> some View {
        NavigationStack {
            content()
                .background(palette.canvas)
                .toolbar(.hidden, for: .navigationBar)
                .toolbarBackground(palette.canvas, for: .tabBar)
                .toolbarBackground(.visible, for: .tabBar)
        }
        .safeAreaInset(edge: .bottom, spacing: 0) { ActivityDock() }
    }
}
