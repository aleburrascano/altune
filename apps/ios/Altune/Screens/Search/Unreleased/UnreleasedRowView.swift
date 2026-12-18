import AltuneSearch
import AltuneStrings
import AltuneTelemetry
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

    private var saveTitle: String {
        cardState == .failed
            ? Strings.Search.Unreleased.Retry.action : Strings.Search.Unreleased.Save.action
    }

    @ViewBuilder private var cardAction: some View {
        switch cardState {
        case .play:
            ActionButton(
                Strings.Library.Track.Play.action, action: .artistUnreleasedVersionPlay
            ) {
                actions.play(row.saveHit)
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .accessibilityLabel(Strings.Library.Track.Play.label(title: row.title))
            .accessibilityIdentifier("unreleased-play-\(row.title)")
        case .add, .failed:
            ActionButton(
                saveTitle,
                action: .artistUnreleasedVersionSave
            ) {
                Task { await actions.save(row.saveHit) }
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .accessibilityLabel(
                cardState == .failed
                    ? Strings.Search.Unreleased.Retry.label(title: row.title)
                    : Strings.Search.Unreleased.Save.label(title: row.title)
            )
            .accessibilityIdentifier("unreleased-save-\(row.title)")
        case .saving:
            HStack(spacing: Tokens.Spacing.sm) {
                ProgressView()
                MutedText(Strings.Search.Save.Saving.status)
            }
            .frame(minHeight: Tokens.Size.touchTarget)
            .accessibilityElement(children: .combine)
        case .unknown:
            MutedText(Strings.Search.Unreleased.Saved.status)
                .frame(minHeight: Tokens.Size.touchTarget, alignment: .leading)
        case .genius:
            if let url = row.geniusURL {
                Link(Strings.Search.Unreleased.GeniusLookup.action, destination: url)
                    .textStyle(.label)
                    .foregroundStyle(palette.accentText)
                    .frame(minHeight: Tokens.Size.touchTarget, alignment: .leading)
                    .accessibilityLabel(
                        Strings.Search.Unreleased.GeniusLookup.label(title: row.title))
            }
        case .open, .disabled:
            EmptyView()
        }
    }

    @ViewBuilder private var versionsButton: some View {
        if let text = row.versionsText, let label = row.versionsLabel {
            ActionButton(text, action: .artistUnreleasedVersionsOpen) { showingVersions = true }
                .buttonStyle(PillButtonStyle(kind: .secondary))
                .accessibilityLabel(label)
                .accessibilityIdentifier("versions-\(row.title)")
        }
    }
}
