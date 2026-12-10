import AltuneSearch
import SwiftUI

struct UnreleasedRowView: View {
    let row: UnreleasedRowValue
    let actions: RowActions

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
                cardAction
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

    private var cardState: UnreleasedCardState {
        actions.isSaving(row.saveHit) ? .saving : row.card
    }

    @ViewBuilder private var cardAction: some View {
        switch cardState {
        case .play:
            Button("Play") { actions.play(row.saveHit) }
                .buttonStyle(PillButtonStyle(kind: .primary))
                .accessibilityLabel("Play \(row.title)")
                .accessibilityIdentifier("unreleased-play-\(row.title)")
        case .add, .failed:
            Button(cardState == .failed ? "Try saving again" : "Save to library") {
                Task { await actions.save(row.saveHit) }
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .accessibilityLabel(
                cardState == .failed ? "Try saving \(row.title) again" : "Save \(row.title)"
            )
            .accessibilityIdentifier("unreleased-save-\(row.title)")
        case .saving:
            HStack(spacing: Tokens.Spacing.sm) {
                ProgressView()
                MutedText("Saving…")
            }
            .frame(minHeight: Tokens.Size.touchTarget)
            .accessibilityElement(children: .combine)
        case .unknown:
            MutedText("Saved to your library")
                .frame(minHeight: Tokens.Size.touchTarget, alignment: .leading)
        case .genius:
            if let url = row.geniusURL {
                Link("Look it up on Genius", destination: url)
                    .textStyle(.label)
                    .foregroundStyle(palette.accentText)
                    .frame(minHeight: Tokens.Size.touchTarget, alignment: .leading)
                    .accessibilityLabel("Look up \(row.title) on Genius")
            }
        case .open, .disabled:
            EmptyView()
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
