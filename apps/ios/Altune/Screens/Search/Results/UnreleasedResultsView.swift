import AltuneSearch
import AltuneStrings
import SwiftUI

struct UnreleasedResultsView: View {
    let model: ResultsModel
    let actions: RowActions
    let isPreview: Bool

    @Environment(\.palette) private var palette

    var body: some View {
        switch model.unreleased.state {
        case .loading:
            LoadingRow(label: Strings.Search.Unreleased.Looking.status)
        case .failed:
            MutedText("Unreleased tracks aren't available right now.")
        case .loaded(let hits):
            loaded(hits)
        }
    }

    @ViewBuilder private func loaded(_ hits: [UnreleasedHit]) -> some View {
        if hits.isEmpty {
            if !isPreview { MutedText(Strings.Search.Unreleased.empty) }
        } else if isPreview {
            preview(hits)
        } else {
            rows(hits)
        }
    }

    private func preview(_ hits: [UnreleasedHit]) -> some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            HStack {
                SectionTitle(Strings.Search.Unreleased.title)
                Spacer()
                if hits.count > model.unreleasedPreviewCount {
                    Button(Strings.Search.SeeAll.action) { model.select(.unreleased) }
                        .textStyle(.bodyStrong)
                        .foregroundStyle(palette.accentText)
                        .frame(minHeight: Tokens.Size.touchTarget)
                        .accessibilityLabel(Strings.Search.Unreleased.SeeAll.label)
                        .accessibilityIdentifier("see-all-unreleased")
                }
            }
            rows(Array(hits.prefix(model.unreleasedPreviewCount)))
        }
    }

    private func rows(_ hits: [UnreleasedHit]) -> some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            ForEach(hits.map(UnreleasedRowValue.init)) { row in
                UnreleasedRowView(row: row, actions: actions)
            }
        }
    }
}
