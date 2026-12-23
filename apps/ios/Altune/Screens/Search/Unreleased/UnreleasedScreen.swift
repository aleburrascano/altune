import AltuneSearch
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct UnreleasedScreen: View {
    @State private var model: UnreleasedListModel

    init(target: DetailTarget, feature: SearchFeature) {
        _model = State(initialValue: feature.makeUnreleasedList(target))
    }

    var body: some View {
        DetailPage {
            DetailGate(
                resolution: model.resolution, kind: .unreleased,
                retryAction: .artistUnreleasedLoadRetry, onRetry: retry
            ) { hit in
                UnreleasedBody(hit: hit, model: model)
            }
        }
        .task { await model.load() }
        .refreshable { await model.refresh() }
        .onDisappear { model.stop() }
    }

    private func retry() {
        Task { await model.retryLoad() }
    }
}

private struct UnreleasedBody: View {
    let hit: Hit
    let model: UnreleasedListModel

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
            VStack(alignment: .leading, spacing: Tokens.Spacing.xs) {
                Text(Strings.Search.Unreleased.Screen.title)
                    .textStyle(.displayL)
                    .foregroundStyle(palette.textPrimary)
                    .accessibilityAddTraits(.isHeader)
                Text(hit.title)
                    .textStyle(.body)
                    .foregroundStyle(palette.textSecondary)
            }
            SearchBox(
                prompt: Strings.Search.Unreleased.Search.title,
                text: Binding(get: { model.text }, set: { model.edit($0) }),
                onSubmit: {},
                onClear: { model.edit("") },
                clearAction: .discoverQueryClear
            )
            ActionMessages(failure: model.rows.listFailure, notice: model.rows.notice)
            content
        }
    }

    @ViewBuilder private var content: some View {
        let view = model.view
        if let failure = view.failure {
            ErrorNotice(
                message: failure, onRetry: { Task { await model.retry() } },
                retryAction: .artistUnreleasedListRetry)
        }
        if view.isLoading {
            LoadingRow(label: Strings.Search.Unreleased.List.Loading.status)
        }
        if let count = view.count {
            Text(count)
                .textStyle(.label)
                .foregroundStyle(palette.textSecondary)
                .accessibilityAddTraits(.updatesFrequently)
        }
        if let emptyText = view.emptyText {
            MutedText(emptyText)
        }
        LazyVStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
            ForEach(view.rows) { row in
                UnreleasedRowView(row: row, actions: model.rows)
            }
        }
        if view.isStillFinding {
            MutedText(Strings.Search.Unreleased.List.Finding.status)
        }
        if view.isBudgetSpent {
            VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                MutedText(Strings.Search.Unreleased.List.Slow.status)
                ActionButton(
                    Strings.Search.CheckAgain.action, action: .artistUnreleasedCheckAgain,
                    perform: { Task { await model.checkAgain() } }
                )
                .buttonStyle(PillButtonStyle(kind: .secondary))
                .disabled(view.isLoading)
            }
        }
    }
}
