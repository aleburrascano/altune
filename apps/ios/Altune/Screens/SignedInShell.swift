import AltuneLibrary
import AltuneSearch
import AltuneTelemetry
import SwiftUI

struct SignedInShell: View {
    let email: String?
    let signOutMessage: String?
    let search: SearchFeature
    let library: LibraryFeature
    let onSignOut: @MainActor @Sendable () -> Void

    @State private var selection: AppTab
    @State private var discoverModel: SearchModel
    @State private var discoverPath: [SearchRoute] = []
    @State private var switchedByApp = false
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
        self.onSignOut = onSignOut
        _selection = State(initialValue: initialTab)
        _discoverModel = State(initialValue: discover ?? search.makeSearchModel())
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
                if switchedByApp {
                    switchedByApp = false
                    return
                }
                let route = tab.route
                let journey = telemetry.begin {
                    ClientEvent.beginNavTapped(env: $0, revisit: navTaps.revisit(route))
                }
                navTaps.started(journey, route: route)
            }
        )
        .onChange(of: presentation.requestedPlaylistID) { _, id in
            if id != nil { selection = .library }
        }
        .downloadsSession()
        .offlineAlerts()
        .fullScreenCover(isPresented: $presentation.isFullPlayerOpen) {
            FullPlayerView()
                .themed()
        }
    }

    @ViewBuilder private func screen(for tab: AppTab) -> some View {
        @Bindable var presentation = presentation
        switch tab {
        case .discover:
            DiscoverTab(
                feature: search, library: library, model: discoverModel, path: $discoverPath)
        case .library:
            LibraryTab(
                feature: library, requestedPlaylistID: $presentation.requestedPlaylistID
            )
            .screenView(.library)
        case .favorites:
            FavoritesTab(
                feature: search, library: library, onSearch: searchFor,
                onRemoved: { [discoverModel] in await discoverModel.rows.loadFavorites() }
            )
            .screenView(.favorites)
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

    private func searchFor(_ query: String) {
        discoverPath = FavoriteOpening.search(query).discoverPath(from: discoverPath)
        if selection != .discover { switchedByApp = true }
        selection = .discover
        Task { await discoverModel.submit(query) }
    }

    private func stack<Content: View>(@ViewBuilder content: () -> Content) -> some View {
        NavigationStack {
            content().shellChrome()
        }
    }
}
