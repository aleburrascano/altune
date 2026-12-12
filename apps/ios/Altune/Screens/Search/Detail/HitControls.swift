import AltuneIcons
import AltunePlayerWiring
import AltuneSearch
import AltuneTelemetry
import SwiftUI

struct HitControls: View {
    let row: ResultRowValue
    let actions: RowActions

    @Environment(\.telemetry) private var telemetry
    @Environment(\.searchEvents) private var searchEvents

    var body: some View {
        ViewThatFits(in: .horizontal) {
            HStack(spacing: Tokens.Spacing.sm) { buttons }
            VStack(spacing: Tokens.Spacing.sm) { buttons }
        }
    }

    @ViewBuilder private var buttons: some View {
        if let play = row.play {
            Button {
                actions.play(row.hit)
            } label: {
                Label(play.text, systemImage: Icon.play.systemName)
            }
            .buttonStyle(PillButtonStyle(kind: .primary))
            .accessibilityLabel(play.label)
            .accessibilityIdentifier("play-button")
        }
        if let save = row.save {
            Button(save.text) {
                SearchTaps.added(row.hit, actions, telemetry, searchEvents)
                Task { await actions.save(row.hit) }
            }
            .buttonStyle(PillButtonStyle(kind: .secondary))
            .disabled(!save.isEnabled)
            .accessibilityLabel(save.label)
            .accessibilityIdentifier("save-button")
        }
        FavoriteButton(row: row, actions: actions)
    }
}

struct FavoriteButton: View {
    let row: ResultRowValue
    let actions: RowActions

    var body: some View {
        ActionButton(.discoverFavoriteToggle) {
            Task { await actions.toggleFavorite(row.hit) }
        } label: {
            Label(
                row.favorite.text,
                systemImage: (row.favorite.isOn ? Icon.favoriteFilled : Icon.favorite).systemName
            )
        }
        .buttonStyle(PillButtonStyle(kind: .secondary))
        .disabled(!row.favorite.isEnabled)
        .accessibilityLabel(row.favorite.label)
        .accessibilityIdentifier("favorite-button")
    }
}
