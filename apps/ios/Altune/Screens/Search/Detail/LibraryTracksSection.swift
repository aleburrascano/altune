import AltuneSearch
import AltuneStrings
import SwiftUI

struct LibraryTracksSection: View {
    let loader: Loader<LibraryTrackPage>?

    @Environment(\.palette) private var palette

    var body: some View {
        if let loader {
            VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                SectionTitle(Strings.Search.Library.title)
                switch loader.view {
                case .loading(let label):
                    LoadingRow(label: label)
                case .failed(let message):
                    ErrorNotice(
                        message: message,
                        onRetry: { Task { await loader.load() } },
                        retryAction: .discoverLibraryRetry
                    )
                case .empty(let text):
                    MutedText(text)
                case .rows(let count, let rows):
                    loaded(count: count, rows: rows)
                }
            }
        }
    }

    @ViewBuilder private func loaded(count: String, rows: [LibraryRowValue]) -> some View {
        Text(count)
            .textStyle(.label)
            .foregroundStyle(palette.textSecondary)
        LazyVStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            ForEach(rows) { row in
                libraryRow(row)
            }
        }
    }

    private func libraryRow(_ row: LibraryRowValue) -> some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
            Text(row.title)
                .textStyle(.bodyStrong)
                .foregroundStyle(palette.textPrimary)
                .lineLimit(2)
            Text(row.line)
                .textStyle(.label)
                .foregroundStyle(palette.textSecondary)
                .lineLimit(2)
            Text(row.status)
                .textStyle(.caption)
                .foregroundStyle(palette.textSecondary)
        }
        .frame(
            maxWidth: .infinity, minHeight: Tokens.Size.minInteractiveHeight, alignment: .leading
        )
        .accessibilityElement(children: .combine)
    }
}
