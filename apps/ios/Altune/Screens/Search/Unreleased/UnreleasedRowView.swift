import AltuneSearch
import SwiftUI

struct UnreleasedRowView: View {
    let row: UnreleasedRowValue

    @Environment(\.palette) private var palette
    @State private var showingVersions = false

    var body: some View {
        HStack(alignment: .top, spacing: Tokens.Spacing.md) {
            Artwork(url: row.coverURL, size: ResultRowView.artworkSize)
            VStack(alignment: .leading, spacing: Tokens.Spacing.xs) {
                Text(row.title)
                    .textStyle(.bodyStrong)
                    .foregroundStyle(palette.textPrimary)
                    .fixedSize(horizontal: false, vertical: true)
                Text(row.details)
                    .textStyle(.label)
                    .foregroundStyle(palette.textSecondary)
                    .fixedSize(horizontal: false, vertical: true)
                openLink
                versionsButton
            }
            Spacer(minLength: 0)
        }
        .padding(.vertical, Tokens.Spacing.xs)
        .sheet(isPresented: $showingVersions) {
            VersionsSheet(row: row)
        }
    }

    @ViewBuilder private var openLink: some View {
        if let url = row.openURL, let label = row.openLabel {
            Link(label, destination: url)
                .textStyle(.label)
                .foregroundStyle(palette.accentText)
                .frame(minHeight: Tokens.Size.touchTarget, alignment: .leading)
        }
    }

    @ViewBuilder private var versionsButton: some View {
        if let text = row.versionsText, let label = row.versionsLabel {
            Button(text) { showingVersions = true }
                .buttonStyle(PillButtonStyle(kind: .secondary))
                .accessibilityLabel(label)
                .accessibilityIdentifier("versions-\(row.title)")
        }
    }
}
