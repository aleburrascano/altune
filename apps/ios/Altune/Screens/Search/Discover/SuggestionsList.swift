import AltuneIcons
import AltuneSearch
import AltuneTelemetry
import SwiftUI

struct SuggestionsList: View {
    let suggestions: [Suggestion]
    let onPick: (Int, String) -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            ForEach(Array(suggestions.enumerated()), id: \.offset) { index, suggestion in
                ActionButton(.discoverSuggestionPick) {
                    onPick(index, suggestion.text)
                } label: {
                    row(suggestion)
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("suggestion-\(suggestion.text)")
            }
        }
    }

    private func row(_ suggestion: Suggestion) -> some View {
        HStack(spacing: Tokens.Spacing.md) {
            Image(systemName: icon(for: suggestion.kind).systemName)
                .foregroundStyle(palette.textSecondary)
                .frame(width: Tokens.Spacing._2xl)
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 0) {
                Text(suggestion.text)
                    .textStyle(.body)
                    .foregroundStyle(palette.textPrimary)
                    .lineLimit(1)
                Text(suggestion.kind.label)
                    .textStyle(.caption)
                    .foregroundStyle(palette.textSecondary)
            }
            Spacer(minLength: 0)
        }
        .frame(minHeight: Tokens.Size.minInteractiveHeight)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }

    private func icon(for kind: SuggestionKind) -> Icon {
        switch kind {
        case .artist: Icon.artist
        case .track: Icon.track
        case .album: Icon.album
        case .query, .other: Icon.search
        }
    }
}
