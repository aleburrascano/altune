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
        switch model.unreleasedView(isPreview: isPreview) {
        case .nothing:
            EmptyView()
        case .loading(let label):
            LoadingRow(label: label)
        case .failed(let message):
            ErrorNotice(
                message: message,
                onRetry: { Task { await model.retryUnreleased() } },
                retryAction: .discoverRetry)
        case .empty(let text):
            MutedText(text)
        case .preview(let hits, let hasMore):
            preview(hits, hasMore: hasMore)
        case .rows(let hits):
            rows(hits)
        }
    }

    private func preview(_ hits: [UnreleasedHit], hasMore: Bool) -> some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            HStack {
                SectionTitle(Strings.Search.Unreleased.title)
                Spacer()
                if hasMore {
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
            rows(hits)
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
