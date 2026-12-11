import AltuneLibrary
import AltuneShared
import AltuneStrings
import SwiftUI

struct PagedBody<Item: Identifiable & Equatable & Sendable, Content: View>: View
where Item.ID: Sendable {
    let list: PagedList<Item>
    let action: String
    let emptyText: String
    let content: ([Item]) -> Content

    init(
        list: PagedList<Item>,
        action: String,
        emptyText: String,
        @ViewBuilder content: @escaping ([Item]) -> Content
    ) {
        self.list = list
        self.action = action
        self.emptyText = emptyText
        self.content = content
    }

    var body: some View {
        switch list.state {
        case .loading:
            LoadingRow(label: Strings.Library.Loading.status)
        case .failed(let failure):
            ErrorNotice(
                message: failure.message(whileTrying: action),
                onRetry: { Task { await list.load() } }
            )
        case .loaded(let items):
            if items.isEmpty {
                MutedText(emptyText)
            } else {
                LazyVStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                    content(items)
                    footer
                }
            }
        }
    }

    @ViewBuilder private var footer: some View {
        if list.isLoadingMore {
            LoadingRow(label: Strings.Library.Loading.status)
        } else if let failure = list.moreFailure {
            ErrorNotice(
                message: failure.message(whileTrying: "load more"),
                onRetry: { Task { await list.loadMore() } }
            )
        } else if list.hasMore {
            Color.clear
                .frame(height: 1)
                .onAppear { Task { await list.loadMore() } }
        }
    }
}
