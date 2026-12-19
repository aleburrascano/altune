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
        switch model.list {
        case .loading(let label):
            LoadingRow(label: label)
        case .failed(let message):
            ErrorNotice(
                message: message,
                onRetry: { Task { await model.reload() } },
                retryAction: .discoverRecentRetry
            )
        case .start:
            EmptyStateView(
                icon: Icon.search,
                title: Strings.Search.Recent.Start.title,
                message: Strings.Search.Recent.Start.body
            )
        case .entries(let entries):
            list(entries)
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
            if let failure = model.refreshFailure {
                ErrorNotice(message: failure)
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
            .disabled(model.isClearing)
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
                    .lineLimit(2)
                Spacer(minLength: 0)
            }
            .frame(minHeight: Tokens.Size.minInteractiveHeight)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("recent-\(entry.query)")
    }
}
