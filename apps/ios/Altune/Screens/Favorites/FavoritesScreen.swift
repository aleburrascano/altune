import AltuneIcons
import AltuneLibrary
import AltuneSearch
import AltuneShared
import AltuneStrings
import SwiftUI

struct FavoritesTab: View {
    let feature: SearchFeature
    let library: LibraryFeature
    let onSearch: @MainActor (String) -> Void

    @State private var model: FavoritesModel
    @State private var path: [SearchRoute]

    init(
        feature: SearchFeature,
        library: LibraryFeature,
        onSearch: @escaping @MainActor (String) -> Void,
        onRemoved: (@MainActor @Sendable () async -> Void)? = nil,
        model: FavoritesModel? = nil,
        path: [SearchRoute] = []
    ) {
        self.feature = feature
        self.library = library
        self.onSearch = onSearch
        let made = model ?? feature.makeFavoritesModel()
        made.onRemoved = onRemoved
        _model = State(initialValue: made)
        _path = State(initialValue: path)
    }

    var body: some View {
        NavigationStack(path: $path) {
            FavoritesScreen(model: model, onOpen: open)
                .shellChrome()
                .navigationDestination(for: SearchRoute.self) { route in
                    SearchDestination(
                        route: route, feature: feature, library: library,
                        onOpen: { path.append(SearchRoute($0)) })
                }
        }
        .environment(\.openSearchRoute) { path.append($0) }
    }

    private func open(_ opening: FavoriteOpening) {
        switch opening {
        case .detail(let target):
            path.append(SearchRoute(target))
        case .search(let query):
            onSearch(query)
        }
    }
}

struct FavoritesScreen: View {
    let model: FavoritesModel
    let onOpen: (FavoriteOpening) -> Void

    var body: some View {
        ScreenScaffold(title: Strings.Favorites.Screen.title) {
            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
                    content
                }
                .padding(.top, Tokens.Spacing.sm)
                .padding(.bottom, Tokens.Spacing._3xl)
            }
            .scrollBounceBehavior(.basedOnSize)
            .refreshable { await model.refresh() }
        }
        .task { await model.refresh() }
    }

    @ViewBuilder private var content: some View {
        switch model.state {
        case .loading:
            LoadingRow(label: Strings.Favorites.Loading.status)
        case .failed(let failure):
            ErrorNotice(
                message: Strings.Favorites.Load.failed(reason: failure.reason),
                onRetry: { Task { await model.load() } },
                retryAction: .favoritesListRetry
            )
        case .loaded(let view):
            if let failure = model.refreshFailure {
                ErrorNotice(message: failure)
            }
            loaded(view)
        }
    }

    @ViewBuilder private func loaded(_ view: FavoritesView) -> some View {
        if view.isEmpty {
            EmptyStateView(
                icon: Icon.favorite,
                title: Strings.Favorites.Empty.title,
                message: Strings.Favorites.Empty.body
            )
        } else {
            MutedText(view.countText)
            ActionMessages(failure: model.removeFailure, notice: nil)
            ForEach(view.groups) { group in
                VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                    SectionTitle(group.title)
                    ForEach(group.entries, id: \.key) { entry in
                        FavoriteRowView(
                            entry: entry,
                            isRemoving: model.isRemoving(entry),
                            onOpen: { onOpen(entry.opening) },
                            onRemove: { Task { await model.remove(entry) } }
                        )
                    }
                }
            }
        }
    }
}

struct FavoriteRowView: View {
    let entry: FavoriteEntry
    let isRemoving: Bool
    let onOpen: @MainActor () -> Void
    let onRemove: @MainActor () -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        HStack(spacing: 0) {
            ActionButton(.favoritesItemOpen, perform: onOpen) { label }
                .buttonStyle(.plain)
            IconButton(
                name: .favoritesItemRemove,
                icon: Icon.favoriteFilled,
                label: Strings.Favorites.Remove.label(title: entry.title),
                isActive: true,
                action: onRemove
            )
            .disabled(isRemoving)
        }
        .padding(.vertical, Tokens.Spacing.xs)
    }

    private var label: some View {
        HStack(spacing: Tokens.Spacing.md) {
            Artwork(
                url: entry.imageURL, size: ResultRowView.artworkSize,
                isRound: entry.section == .artist)
            VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
                Text(entry.title)
                    .textStyle(.bodyStrong)
                    .foregroundStyle(palette.textPrimary)
                    .lineLimit(1)
                if let subtitle = entry.subtitle, !subtitle.isEmpty {
                    Text(subtitle)
                        .textStyle(.label)
                        .foregroundStyle(palette.textSecondary)
                        .lineLimit(1)
                }
            }
            Spacer(minLength: 0)
        }
        .frame(minHeight: Tokens.Size.minInteractiveHeight)
        .contentShape(Rectangle())
    }
}
