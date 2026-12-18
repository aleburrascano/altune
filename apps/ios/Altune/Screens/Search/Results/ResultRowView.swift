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
    @Environment(\.rowAppeared) private var rowAppeared

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
            HStack(spacing: 0) {
                main
                trailing
            }
            if let error = row.error {
                ErrorNotice(message: error)
            }
        }
        .padding(.vertical, Tokens.Spacing.xs)
        .onAppear { rowAppeared() }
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
                    .lineLimit(2)
                Text(row.line)
                    .textStyle(.label)
                    .foregroundStyle(palette.textSecondary)
                    .lineLimit(2)
                if let note = row.libraryNote {
                    Text(note)
                        .textStyle(.caption)
                        .foregroundStyle(palette.accentText)
                        .lineLimit(2)
                }
            }
            Spacer(minLength: 0)
        }
        .frame(minHeight: Tokens.Size.minInteractiveHeight)
        .contentShape(Rectangle())
    }

    private var trailing: some View {
        HStack(spacing: 0) {
            if let save = row.save {
                SaveButton(hit: row.hit, save: save, actions: actions, isDisabled: savesDisabled)
            }
            if let play = row.play {
                IconButton(name: .discoverResultPlay, icon: Icon.play, label: play.label) {
                    actions.play(row.hit)
                }
            }
            if row.favorite.isWorking {
                ProgressView()
                    .frame(width: Tokens.Size.touchTarget, height: Tokens.Size.touchTarget)
                    .accessibilityLabel(row.favorite.label)
            } else {
                IconButton(
                    name: .discoverFavoriteToggle,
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
}

struct SaveButton: View {
    let hit: Hit
    let save: ResultRowValue.Save
    let actions: RowActions
    var isDisabled = false

    @Environment(\.palette) private var palette

    var body: some View {
        switch save.state {
        case .saving:
            ProgressView()
                .frame(width: Tokens.Size.touchTarget, height: Tokens.Size.touchTarget)
                .accessibilityLabel(save.label)
        case .ready, .unknown:
            Image(systemName: Icon.checkCircleFilled.systemName)
                .foregroundStyle(palette.accentText)
                .frame(width: Tokens.Size.touchTarget, height: Tokens.Size.touchTarget)
                .accessibilityLabel(save.label)
        case .add, .failed:
            AddHitButton(hit: hit, actions: actions) {
                IconGlyph(icon: save.state == .failed ? Icon.retryCircle : Icon.addCircle)
            }
            .buttonStyle(.plain)
            .accessibilityLabel(save.label)
            .disabled(isDisabled)
        }
    }
}
