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
            if model.filteredHits.isEmpty {
                if let none = filter.kind?.noneFoundText {
                    MutedText(none)
                }
            } else {
                HitRows(hits: model.filteredHits, actions: actions)
            }
            morePages
        }
    }

    @ViewBuilder private var morePages: some View {
        if case .failed(let message) = model.morePages {
            ErrorNotice(message: message)
        }
        if model.showsLoadMore {
            ActionButton(model.loadMoreTitle, action: .discoverMoreLoad) {
                Task { await model.loadMore() }
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .disabled(model.morePages == .loading)
            .accessibilityIdentifier("load-more")
        }
    }
}
