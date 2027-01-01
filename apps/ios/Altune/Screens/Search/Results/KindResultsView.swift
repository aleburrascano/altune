import AltuneSearch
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
        }
    }
}
