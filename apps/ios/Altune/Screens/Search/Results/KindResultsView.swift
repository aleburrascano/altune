import AltuneSearch
import SwiftUI

struct KindResultsView: View {
    let model: ResultsModel
    let actions: RowActions
    let filter: ResultsFilter

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
            if hits.isEmpty {
                MutedText("No \(title.lowercased()) found.")
            } else {
                HitRows(hits: hits, actions: actions)
            }
            morePages
        }
    }

    private var title: String {
        filter.title
    }

    private var hits: [Hit] {
        guard let kind = filter.kind else { return [] }
        return model.hits.ofKind(kind)
    }

    @ViewBuilder private var morePages: some View {
        if case .failed(let message) = model.morePages {
            ErrorNotice(message: message)
        }
        if model.hasMorePages || model.morePages != .idle {
            Button(loadMoreTitle) { Task { await model.loadMore() } }
                .buttonStyle(PillButtonStyle(kind: .secondary))
                .disabled(model.morePages == .loading)
                .accessibilityIdentifier("load-more")
        }
    }

    private var loadMoreTitle: String {
        switch model.morePages {
        case .loading: "Loading more…"
        case .failed: "Try loading more again"
        case .idle: "Load more"
        }
    }
}
