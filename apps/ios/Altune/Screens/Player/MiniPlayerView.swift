import AltuneIcons
import AltunePlayback
import AltunePlayerWiring
import AltuneStrings
import SwiftUI

struct MiniPlayerView: View {
    private static let progressHeight: CGFloat = 2
    private static let artworkSize: CGFloat = 44

    @Environment(PlayerController.self) private var player
    @Environment(PlayerPresentation.self) private var presentation
    @Environment(\.palette) private var palette

    var body: some View {
        let snapshot = player.snapshot
        if let track = snapshot.current {
            VStack(spacing: 0) {
                progress(snapshot)
                HStack(spacing: Tokens.Spacing.sm) {
                    openButton(snapshot, track)
                    controls(snapshot, track)
                }
                .padding(.horizontal, Tokens.Spacing.lg)
                .padding(.vertical, Tokens.Spacing.sm)
            }
            .background(palette.surface)
            .overlay(alignment: .top) {
                Rectangle().fill(palette.border).frame(height: 0.5)
            }
        }
    }

    private func progress(_ snapshot: PlayerSnapshot) -> some View {
        let fraction = PlaybackDisplay.progress(
            positionMs: snapshot.positionMs, durationMs: snapshot.durationMs)
        return GeometryReader { geometry in
            ZStack(alignment: .leading) {
                Rectangle().fill(palette.border)
                Rectangle()
                    .fill(palette.accent)
                    .frame(width: geometry.size.width * fraction)
                    .animation(.linear(duration: 0.2), value: fraction)
            }
        }
        .frame(height: Self.progressHeight)
        .accessibilityHidden(true)
    }

    private func openButton(_ snapshot: PlayerSnapshot, _ track: QueueTrack) -> some View {
        ActionButton(.playerUiPlayerOpen) {
            presentation.isFullPlayerOpen = true
        } label: {
            TrackLine(
                track: track,
                artworkSize: Self.artworkSize,
                subtitle: snapshot.miniSubtitle,
                subtitleColor: snapshot.phase == .failed ? palette.danger : nil
            )
            .frame(minHeight: Tokens.Size.touchTarget)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(snapshot.miniDescription)
        .accessibilityHint(Strings.Playback.Mini.Open.hint)
        .accessibilityIdentifier("mini-player")
    }

    @ViewBuilder
    private func controls(_ snapshot: PlayerSnapshot, _ track: QueueTrack) -> some View {
        let control = snapshot.control
        PlayerIconButton(
            action: control.catalogAction, icon: control.icon, label: control.label, size: 22
        ) {
            player.perform(control)
        }
        .accessibilityIdentifier("mini-player-control")
        if snapshot.hasNext, !track.isPreview, control != .skip {
            PlayerIconButton(
                action: .playerUiTransportNext,
                icon: Icon.next, label: Strings.Playback.Transport.NextTrack.action, size: 18
            ) {
                player.skipNext()
            }
        }
    }
}
