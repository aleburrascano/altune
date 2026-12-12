import AltuneIcons
import AltunePlayerWiring
import AltuneSearch
import SwiftUI

struct ResultRowView: View {
    static let artworkSize: CGFloat = 56

    let row: ResultRowValue
    let actions: RowActions
    var savesDisabled = false

    @Environment(\.palette) private var palette
    @Environment(\.resultTapped) private var resultTapped

    var body: some View {
        HStack(spacing: 0) {
            main
            trailing
        }
        .padding(.vertical, Tokens.Spacing.xs)
    }

    @ViewBuilder private var main: some View {
        if let target = row.detail {
            NavigationLink(value: SearchRoute(target)) { label }
                .buttonStyle(.plain)
                .simultaneousGesture(TapGesture().onEnded { resultTapped(row.hit) })
                .accessibilityIdentifier("hit-\(row.hit.kind.rawValue)-\(row.title)")
        } else {
            label
        }
    }

    private var label: some View {
        HStack(spacing: Tokens.Spacing.md) {
            Artwork(url: row.imageURL, size: Self.artworkSize, isRound: row.isRound)
            VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
                Text(row.title)
                    .textStyle(.bodyStrong)
                    .foregroundStyle(palette.textPrimary)
                    .lineLimit(1)
                Text(row.line)
                    .textStyle(.label)
                    .foregroundStyle(palette.textSecondary)
                    .lineLimit(1)
                if let note = row.libraryNote {
                    Text(note)
                        .textStyle(.caption)
                        .foregroundStyle(palette.accentText)
                        .lineLimit(1)
                }
            }
            Spacer(minLength: 0)
        }
        .frame(minHeight: Tokens.Size.minInteractiveHeight)
        .contentShape(Rectangle())
    }

    private var trailing: some View {
        HStack(spacing: 0) {
            if row.save != nil {
                SaveButton(hit: row.hit, actions: actions, isDisabled: savesDisabled)
            }
            if let play = row.play {
                IconButton(icon: Icon.play, label: play.label) {
                    actions.play(row.hit)
                }
            }
            IconButton(
                icon: row.favorite.isOn ? Icon.favoriteFilled : Icon.favorite,
                label: row.favorite.label,
                isActive: row.favorite.isOn
            ) {
                Task { await actions.toggleFavorite(row.hit) }
            }
            .disabled(!row.favorite.isEnabled)
        }
    }
}

struct SaveButton: View {
    let hit: Hit
    let actions: RowActions
    var isDisabled = false

    @Environment(\.palette) private var palette
    @Environment(\.telemetry) private var telemetry
    @Environment(\.searchEvents) private var searchEvents

    private var state: SaveState {
        actions.isSaving(hit) ? .saving : hit.saveState
    }

    var body: some View {
        switch state {
        case .saving:
            ProgressView()
                .frame(width: Tokens.Size.touchTarget, height: Tokens.Size.touchTarget)
                .accessibilityLabel(state.label(for: hit.title))
        case .ready, .unknown:
            Image(systemName: Icon.checkCircleFilled.systemName)
                .foregroundStyle(palette.accentText)
                .frame(width: Tokens.Size.touchTarget, height: Tokens.Size.touchTarget)
                .accessibilityLabel(state.label(for: hit.title))
        case .add, .failed:
            IconButton(
                icon: state == .failed ? Icon.retryCircle : Icon.addCircle,
                label: state.label(for: hit.title)
            ) {
                SearchTaps.added(hit, actions, telemetry, searchEvents)
                Task { await actions.save(hit) }
            }
            .disabled(isDisabled)
        }
    }
}
