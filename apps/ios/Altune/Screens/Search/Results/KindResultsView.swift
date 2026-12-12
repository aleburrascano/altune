import AltuneSearch
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct KindResultsView: View {
    let model: ResultsModel
    let actions: RowActions
    let filter: ResultsFilter

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
            if hits.isEmpty {
                if let none = filter.kind?.noneFoundText {
                    MutedText(none)
                }
            } else {
                HitRows(hits: hits, actions: actions)
            }
            morePages
        }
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
            ActionButton(loadMoreTitle, action: .discoverMoreLoad) {
                Task { await model.loadMore() }
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
                .disabled(model.morePages == .loading)
                .accessibilityIdentifier("load-more")
        }
    }

    private var loadMoreTitle: String {
        switch model.morePages {
        case .loading: Strings.Search.LoadMore.Loading.status
        case .failed: Strings.Search.LoadMore.Retry.action
        case .idle: Strings.Library.LoadMore.action
        }
    }
}
