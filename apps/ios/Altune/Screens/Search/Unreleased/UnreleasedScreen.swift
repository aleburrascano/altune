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
        .onDisappear { model.stop() }
    }

    private func retry() {
        Task {
            await model.resolution.retry()
            await model.load()
        }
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
                onClear: { model.edit("") }
            )
            ActionMessages(failure: model.actions.listFailure, notice: model.actions.notice)
            content
        }
    }

    @ViewBuilder private var content: some View {
        if let failure = model.failure {
            ErrorNotice(
                message: failure, onRetry: { Task { await model.retry() } },
                retryAction: .artistUnreleasedListRetry)
        }
        if model.list == nil {
            if model.failure == nil {
                LoadingRow(label: Strings.Search.Unreleased.List.Loading.status)
            }
        } else {
            if model.isLoading {
                LoadingRow(label: Strings.Search.Unreleased.List.Loading.status)
            }
            loaded
        }
    }

    @ViewBuilder private var loaded: some View {
        let rows = model.rows
        Text(Strings.Library.Tracks.count(count: rows.count))
            .textStyle(.label)
            .foregroundStyle(palette.textSecondary)
            .accessibilityAddTraits(.updatesFrequently)
        if rows.isEmpty && !model.isPending {
            MutedText(model.emptyText)
        }
        LazyVStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
            ForEach(rows) { row in
                UnreleasedRowView(row: row, actions: model.actions)
            }
        }
        if model.isStillFinding {
            MutedText(Strings.Search.Unreleased.List.Finding.status)
        }
        if model.isBudgetSpent {
            VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                MutedText(Strings.Search.Unreleased.List.Slow.status)
                ActionButton(
                    Strings.Search.CheckAgain.action, action: .artistUnreleasedCheckAgain,
                    perform: { Task { await model.checkAgain() } }
                )
                .buttonStyle(PillButtonStyle(kind: .secondary))
            }
        }
    }
}
