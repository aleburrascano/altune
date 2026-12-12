import AltuneLibrary
import AltuneShared
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct PagedBody<Item: Identifiable & Equatable & Sendable, Content: View>: View
where Item.ID: Sendable {
    let list: PagedList<Item>
    let failed: (String) -> String
    let retryAction: ActionName
    let emptyText: String
    let content: ([Item]) -> Content

    init(
        list: PagedList<Item>,
        failed: @escaping (String) -> String,
        retryAction: ActionName,
        emptyText: String,
        @ViewBuilder content: @escaping ([Item]) -> Content
    ) {
        self.list = list
        self.failed = failed
        self.retryAction = retryAction
        self.emptyText = emptyText
        self.content = content
    }

    var body: some View {
        switch list.state {
        case .loading:
            LoadingRow(label: Strings.Library.Loading.status)
        case .failed(let failure):
            ErrorNotice(
                message: failed(failure.reason),
                onRetry: { Task { await list.load() } },
                retryAction: retryAction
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
                message: Strings.Library.LoadMore.failed(reason: failure.reason),
                onRetry: { Task { await list.loadMore() } },
                retryAction: retryAction
            )
        } else if list.hasMore {
            Color.clear
                .frame(height: 1)
                .onAppear { Task { await list.loadMore() } }
        }
    }
}
