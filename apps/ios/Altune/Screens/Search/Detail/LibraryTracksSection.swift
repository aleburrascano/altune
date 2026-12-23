import AltuneSearch
import AltuneStrings
import SwiftUI

struct LibraryTracksSection: View {
    let library: LibraryTracks?

    @Environment(\.palette) private var palette

    var body: some View {
        if let library {
            VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                SectionTitle(Strings.Search.Library.title)
                switch library.view {
                case .loading(let label):
                    LoadingRow(label: label)
                case .failed(let message):
                    ErrorNotice(
                        message: message,
                        onRetry: { Task { await library.retry() } },
                        retryAction: .discoverLibraryRetry
                    )
                case .empty(let text):
                    MutedText(text)
                case .rows(let count, let rows, let end):
                    loaded(library, count: count, rows: rows, end: end)
                }
            }
        }
    }

    @ViewBuilder private func loaded(
        _ library: LibraryTracks,
        count: String,
        rows: [LibraryRowValue],
        end: LibraryListEnd
    ) -> some View {
        Text(count)
            .textStyle(.label)
            .foregroundStyle(palette.textSecondary)
        LazyVStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            ForEach(rows) { row in
                libraryRow(row)
                    .onAppear { Task { await library.rowAppeared(row.id) } }
            }
            listEnd(end, of: library)
        }
    }

    @ViewBuilder private func listEnd(
        _ end: LibraryListEnd,
        of library: LibraryTracks
    ) -> some View {
        switch end {
        case .nothing:
            EmptyView()
        case .loading(let label):
            LoadingRow(label: label)
        case .retry(let message):
            ErrorNotice(
                message: message,
                onRetry: { Task { await library.retryNextPage() } },
                retryAction: .discoverLibraryRetry
            )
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
