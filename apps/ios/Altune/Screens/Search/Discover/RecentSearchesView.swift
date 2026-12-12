import AltuneIcons
import AltuneSearch
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct RecentSearchesView: View {
    let model: RecentSearchesModel
    let onPick: (String) -> Void

    @Environment(\.palette) private var palette
    @State private var confirmingClear = false

    var body: some View {
        switch model.entries {
        case .loading:
            LoadingRow(label: Strings.Search.Recent.Loading.status)
        case .failed(let failure):
            ErrorNotice(
                message: Strings.Search.Recent.Load.failed(reason: failure.reason),
                onRetry: { Task { await model.reload() } },
                retryAction: .discoverRecentRetry
            )
        case .loaded(let entries):
            if entries.isEmpty {
                EmptyStateView(
                    icon: Icon.search,
                    title: Strings.Search.Recent.Start.title,
                    message: Strings.Search.Recent.Start.body
                )
            } else {
                list(entries)
            }
        }
    }

    private func list(_ entries: [HistoryEntry]) -> some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            HStack {
                SectionTitle(Strings.Search.Recent.title)
                Spacer()
                ActionButton(Strings.Search.Recent.Clear.action, action: .discoverRecentClearOpen) {
                    confirmingClear = true
                }
                .textStyle(.bodyStrong)
                .foregroundStyle(palette.accentText)
                .frame(minHeight: Tokens.Size.touchTarget)
                .disabled(model.isClearing)
            }
            if let failure = model.clearFailure {
                ActionMessages(failure: failure, notice: nil)
            }
            ForEach(Array(entries.enumerated()), id: \.offset) { _, entry in
                row(entry)
            }
        }
        .confirmationDialog(
            Strings.Search.Recent.ClearDialog.title, isPresented: $confirmingClear
        ) {
            ActionButton(
                Strings.Search.Recent.Clear.confirm, action: .discoverRecentClear,
                role: .destructive
            ) {
                Task { await model.clear() }
            }
        }
    }

    private func row(_ entry: HistoryEntry) -> some View {
        ActionButton(.discoverRecentPick) {
            onPick(entry.query)
        } label: {
            HStack(spacing: Tokens.Spacing.md) {
                Image(systemName: Icon.recent.systemName)
                    .foregroundStyle(palette.textSecondary)
                    .accessibilityHidden(true)
                Text(entry.query)
                    .textStyle(.body)
                    .foregroundStyle(palette.textPrimary)
                    .lineLimit(1)
                Spacer(minLength: 0)
            }
            .frame(minHeight: Tokens.Size.minInteractiveHeight)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("recent-\(entry.query)")
    }
}
