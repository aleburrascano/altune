import AltuneIcons
import AltuneSearch
import SwiftUI

struct RecentSearchesView: View {
    let model: RecentSearchesModel
    let onPick: (String) -> Void

    @Environment(\.palette) private var palette
    @State private var confirmingClear = false

    var body: some View {
        switch model.entries {
        case .loading:
            LoadingRow(label: "Loading recent searches…")
        case .failed(let failure):
            ErrorNotice(
                message: failure.message(whileTrying: "load recent searches"),
                onRetry: { Task { await model.reload() } }
            )
        case .loaded(let entries):
            if entries.isEmpty {
                EmptyStateView(
                    icon: Icon.search,
                    title: "Search for music",
                    message: "Find tracks, albums and artists to play or save."
                )
            } else {
                list(entries)
            }
        }
    }

    private func list(_ entries: [HistoryEntry]) -> some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            HStack {
                SectionTitle("Recent searches")
                Spacer()
                Button("Clear") { confirmingClear = true }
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
        .confirmationDialog("Clear your recent searches?", isPresented: $confirmingClear) {
            Button("Clear recent searches", role: .destructive) {
                Task { await model.clear() }
            }
        }
    }

    private func row(_ entry: HistoryEntry) -> some View {
        Button {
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
