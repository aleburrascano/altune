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
                switch loader.state {
                case .loading:
                    LoadingRow(label: Strings.Library.Loading.status)
                case .failed(let failure):
                    ErrorNotice(
                        message: Strings.Search.Load.failed(reason: failure.reason),
                        onRetry: { Task { await loader.load() } },
                        retryAction: .discoverLibraryRetry
                    )
                case .loaded(let page):
                    loaded(page)
                }
            }
        }
    }

    @ViewBuilder private func loaded(_ page: LibraryTrackPage) -> some View {
        if page.items.isEmpty {
            MutedText(Strings.Search.Library.empty)
        } else {
            Text(Strings.Search.Library.count(count: page.total))
                .textStyle(.label)
                .foregroundStyle(palette.textSecondary)
            LazyVStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                ForEach(page.items.map(LibraryRowValue.init)) { row in
                    libraryRow(row)
                }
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
