import AltuneSearch
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct KindResultsView: View {
    let model: ResultsModel
    let actions: RowActions

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.md) {
            if let none = model.noneFoundText {
                MutedText(none)
            }
            HitRows(hits: model.filteredHits, actions: actions)
            morePages
        }
    }

    @ViewBuilder private var morePages: some View {
        if let message = model.morePages.failure {
            ErrorNotice(message: message)
        }
        if model.showsLoadMore {
            ActionButton(model.loadMoreTitle, action: .discoverMoreLoad) {
                Task { await model.loadMore() }
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .disabled(!model.morePages.canLoad)
            .accessibilityIdentifier("load-more")
        }
    }
}
