import AltuneLibrary
import AltuneSearch
import AltuneTelemetry
import SwiftUI

struct SignedInShell: View {
    let email: String?
    let signOutMessage: String?
    let search: SearchFeature
    let library: LibraryFeature
    let discover: SearchModel?
    let onSignOut: @MainActor @Sendable () -> Void

    @State private var selection: AppTab
    @Environment(PlayerPresentation.self) private var presentation
    @Environment(\.telemetry) private var telemetry
    @Environment(\.navTaps) private var navTaps
    @State private var maintenance: MaintenanceModel

    init(
        email: String?,
        signOutMessage: String?,
        search: SearchFeature,
        library: LibraryFeature,
        initialTab: AppTab = .discover,
        discover: SearchModel? = nil,
        onSignOut: @escaping @MainActor @Sendable () -> Void
    ) {
        self.email = email
        self.signOutMessage = signOutMessage
        self.search = search
        self.library = library
        self.discover = discover
        self.onSignOut = onSignOut
        _selection = State(initialValue: initialTab)
        _maintenance = State(initialValue: library.makeMaintenanceModel())
    }

    var body: some View {
        @Bindable var presentation = presentation
        TabView(selection: $selection) {
            ForEach(AppTab.allCases, id: \.self) { tab in
                screen(for: tab)
                    .safeAreaInset(edge: .bottom, spacing: 0) { ActivityDock() }
                    .onAppear { navTaps.visible(tab.route) }
                    .tabItem { Label(tab.title, systemImage: tab.icon.systemName) }
                    .tag(tab)
            }
        }
        .onActionChange(
            of: selection, .appShellTabSelect,
            journey: { tab in
                let route = tab.route
                let journey = telemetry.begin {
                    ClientEvent.beginNavTapped(env: $0, revisit: navTaps.revisit(route))
                }
                navTaps.started(journey, route: route)
            }
        )
        .downloadsSession()
        .offlineAlerts()
        .fullScreenCover(isPresented: $presentation.isFullPlayerOpen) {
            FullPlayerView()
                .themed()
        }
    }

    @ViewBuilder private func screen(for tab: AppTab) -> some View {
        switch tab {
        case .discover:
            DiscoverTab(feature: search, library: library, model: discover)
        case .library:
            LibraryTab(feature: library)
                .screenView(.library)
        case .settings:
            stack {
                SettingsScreen(
                    email: email,
                    signOutMessage: signOutMessage,
                    maintenance: maintenance,
                    onSignOut: onSignOut
                )
                .screenView(.settings)
            }
        }
    }

    private func stack<Content: View>(@ViewBuilder content: () -> Content) -> some View {
        NavigationStack {
            content().shellChrome()
        }
    }
}
