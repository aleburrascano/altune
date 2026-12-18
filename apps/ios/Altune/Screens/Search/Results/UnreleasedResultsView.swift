import AltuneSearch
import AltuneStrings
import AltuneTelemetry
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
            ErrorNotice(
                message: Strings.Search.Unreleased.Unavailable.failed,
                onRetry: { Task { await model.unreleased.load() } },
                retryAction: .discoverRetry)
        case .loaded(let hits):
            loaded(hits)
        }
    }

    @ViewBuilder private func loaded(_ hits: [UnreleasedHit]) -> some View {
        if hits.isEmpty {
            if !isPreview { MutedText(Strings.Search.Unreleased.empty) }
        } else if isPreview {
            preview
        } else {
            rows(hits)
        }
    }

    private var preview: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            HStack {
                SectionTitle(Strings.Search.Unreleased.title)
                Spacer()
                if model.hasMoreUnreleased {
                    ActionButton(Strings.Search.SeeAll.action, action: .discoverSeeAllOpen) {
                        model.select(.unreleased)
                    }
                    .textStyle(.bodyStrong)
                    .foregroundStyle(palette.accentText)
                    .frame(minHeight: Tokens.Size.touchTarget)
                    .accessibilityLabel(Strings.Search.Unreleased.SeeAll.label)
                    .accessibilityIdentifier("see-all-unreleased")
                }
            }
            rows(model.unreleasedPreview)
        }
    }

    private func rows(_ hits: [UnreleasedHit]) -> some View {
        LazyVStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            ForEach(hits.map(actions.unreleasedRow)) { row in
                UnreleasedRowView(row: row, actions: actions)
            }
        }
    }
}
