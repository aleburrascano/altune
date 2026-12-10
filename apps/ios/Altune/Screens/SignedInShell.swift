import AltuneSearch
import SwiftUI

struct SignedInShell: View {
    let email: String?
    let signOutMessage: String?
    let search: SearchFeature
    let onSignOut: () -> Void

    @State private var selection = AppTab.discover
    @Environment(PlayerPresentation.self) private var presentation

    var body: some View {
        @Bindable var presentation = presentation
        TabView(selection: $selection) {
            ForEach(AppTab.allCases, id: \.self) { tab in
                screen(for: tab)
                    .safeAreaInset(edge: .bottom, spacing: 0) { ActivityDock() }
                    .tabItem { Label(tab.title, systemImage: tab.systemImage) }
                    .tag(tab)
            }
        }
        .downloadsSession()
        .fullScreenCover(isPresented: $presentation.isFullPlayerOpen) {
            FullPlayerView()
                .themed()
        }
    }

    @ViewBuilder private func screen(for tab: AppTab) -> some View {
        switch tab {
        case .discover:
            DiscoverTab(feature: search)
        case .library:
            stack { LibraryScreen().screenView("/library") }
        case .settings:
            stack {
                SettingsScreen(email: email, signOutMessage: signOutMessage, onSignOut: onSignOut)
                    .screenView("/settings")
            }
        }
    }

    private func stack<Content: View>(@ViewBuilder content: () -> Content) -> some View {
        NavigationStack {
            content().shellChrome()
        }
    }
}
