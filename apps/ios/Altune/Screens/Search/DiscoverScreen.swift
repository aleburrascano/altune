import AltuneLibrary
import AltunePlayerWiring
import AltuneSearch
import AltuneStrings
import SwiftUI

struct DiscoverTab: View {
    let feature: SearchFeature
    let library: LibraryFeature

    @State private var model: SearchModel
    @Binding private var path: [SearchRoute]

    init(
        feature: SearchFeature,
        library: LibraryFeature,
        model: SearchModel? = nil,
        path: Binding<[SearchRoute]> = .constant([])
    ) {
        self.feature = feature
        self.library = library
        _model = State(initialValue: model ?? feature.makeSearchModel())
        _path = path
    }

    var body: some View {
        NavigationStack(path: $path) {
            DiscoverScreen(model: model)
                .shellChrome()
                .navigationDestination(for: SearchRoute.self) { route in
                    SearchDestination(
                        route: route, feature: feature, library: library,
                        onOpen: { path.append(SearchRoute($0)) })
                }
        }
        .environment(\.openSearchRoute) { path.append($0) }
    }
}

struct DiscoverScreen: View {
    let model: SearchModel

    @Environment(\.telemetry) private var telemetry
    @Environment(\.searchEvents) private var searchEvents

    var body: some View {
        ScreenScaffold(title: Strings.Search.Discover.title) {
            ScrollView {
                VStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
                    SearchBox(
                        prompt: Strings.Search.Query.placeholder,
                        text: Binding(get: { model.text }, set: { model.edit($0) }),
                        onSubmit: { submit(model.text) },
                        onClear: { model.clear() }
                    )
                    if let hint = model.hint {
                        MutedText(hint)
                    }
                    content
                }
                .padding(.top, Tokens.Spacing.sm)
                .padding(.bottom, Tokens.Spacing._3xl)
            }
            .scrollDismissesKeyboard(.interactively)
            .scrollBounceBehavior(.basedOnSize)
        }
        .screenView(.search)
        .task { await model.appear() }
        .onDisappear { model.disappear() }
    }

    @ViewBuilder private var content: some View {
        if !model.suggestions.isEmpty {
            SuggestionsList(suggestions: model.suggestions) { index, text in
                model.suggestionPicked(at: index)
                submit(text)
            }
        } else if let results = model.results {
            ResultsView(
                model: results,
                actions: model.rows,
                onSearchInstead: { query in Task { await model.searchInstead(for: query) } }
            )
        } else {
            RecentSearchesView(model: model.recent) { query in
                submit(query)
            }
        }
    }

    private func submit(_ text: String) {
        if SearchQuery.isSearchable(SearchQuery.committable(text)) {
            SearchTaps.submitted(telemetry, searchEvents)
        }
        Task { await model.submit(text) }
    }
}
