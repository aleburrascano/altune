import AltuneSearch
import SwiftUI

struct SignedInShell: View {
    let email: String?
    let signOutMessage: String?
    let search: SearchFeature
    let onSignOut: () -> Void

    @State private var selection = AppTab.discover

    var body: some View {
        TabView(selection: $selection) {
            ForEach(AppTab.allCases, id: \.self) { tab in
                screen(for: tab)
                    .safeAreaInset(edge: .bottom, spacing: 0) { ActivityDock() }
                    .tabItem { Label(tab.title, systemImage: tab.systemImage) }
                    .tag(tab)
            }
        }
        .downloadsSession()
    }

    @ViewBuilder private func screen(for tab: AppTab) -> some View {
        switch tab {
        case .discover:
            DiscoverTab(feature: search)
        case .library:
            stack { LibraryScreen() }
        case .settings:
            stack {
                SettingsScreen(email: email, signOutMessage: signOutMessage, onSignOut: onSignOut)
            }
        }
    }

    private func stack<Content: View>(@ViewBuilder content: () -> Content) -> some View {
        NavigationStack {
            content().shellChrome()
        }
    }
}
