import AltuneSearch
import SwiftUI

struct UnreleasedResultsView: View {
    let model: ResultsModel
    let actions: RowActions
    let isPreview: Bool

    @Environment(\.palette) private var palette

    var body: some View {
        switch model.unreleased.state {
        case .loading:
            LoadingRow(label: "Looking for unreleased tracks…")
        case .failed:
            MutedText("Unreleased tracks aren't available right now.")
        case .loaded(let hits):
            loaded(hits)
        }
    }

    @ViewBuilder private func loaded(_ hits: [UnreleasedHit]) -> some View {
        if hits.isEmpty {
            if !isPreview { MutedText("No unreleased tracks found.") }
        } else if isPreview {
            preview(hits)
        } else {
            rows(hits)
        }
    }

    private func preview(_ hits: [UnreleasedHit]) -> some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            HStack {
                SectionTitle("Unreleased")
                Spacer()
                if hits.count > model.unreleasedPreviewCount {
                    Button("See all") { model.select(.unreleased) }
                        .textStyle(.bodyStrong)
                        .foregroundStyle(palette.accentText)
                        .frame(minHeight: Tokens.Size.touchTarget)
                        .accessibilityLabel("See all unreleased")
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
