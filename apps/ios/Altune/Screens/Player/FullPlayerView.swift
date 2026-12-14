import AltuneIcons
import AltunePlayback
import AltunePlayerWiring
import AltuneStrings
import SwiftUI

private enum PlayerSheet: String, Identifiable {
    case queue
    case lyrics
    case options

    var id: String { rawValue }
}

struct FullPlayerView: View {
    private static let artworkMargin = Tokens.Spacing._3xl
    private static let minArtwork: CGFloat = 160
    private static let controlsAndInfoHeight: CGFloat = 400
    private static let playButtonSize: CGFloat = 64

    @Environment(PlayerController.self) private var player
    @Environment(PlayerPresentation.self) private var presentation
    @Environment(\.palette) private var palette
    @State private var sheet: PlayerSheet?

    var body: some View {
        let snapshot = player.snapshot
        VStack(spacing: 0) {
            header(snapshot)
            GeometryReader { geometry in
                ScrollView {
                    if let track = snapshot.current {
                        page(snapshot, track, side: artworkSide(in: geometry.size))
                    }
                }
                .scrollBounceBehavior(.basedOnSize)
            }
        }
        .background(palette.canvas.ignoresSafeArea())
        .screenView(.player)
        .sheet(item: $sheet) { sheet in
            sheetContent(sheet)
        }
        .onChange(of: snapshot.current == nil) { _, empty in
            if empty { presentation.isFullPlayerOpen = false }
        }
    }

    private func header(_ snapshot: PlayerSnapshot) -> some View {
        HStack(spacing: Tokens.Spacing.md) {
            PlayerIconButton(
                action: .playerUiPlayerClose,
                icon: Icon.chevronDown, label: Strings.Playback.Player.Close.label, size: 22
            ) {
                presentation.isFullPlayerOpen = false
            }
            .accessibilityIdentifier("player-close")
            .frame(maxWidth: .infinity, alignment: .leading)
            Text(snapshot.statusLabel)
                .textStyle(.caption)
                .foregroundStyle(statusColor(snapshot.statusTone))
                .accessibilityAddTraits(.isHeader)
            HStack(spacing: Tokens.Spacing.xs) {
                PlayerIconButton(
                    action: .playerUiLyricsOpen,
                    icon: Icon.lyrics, label: Strings.Playback.Lyrics.Open.label, size: 18
                ) {
                    sheet = .lyrics
                }
                .accessibilityIdentifier("player-lyrics")
                if snapshot.queue.count > 1 {
                    PlayerIconButton(
                        action: .playerUiQueueOpen,
                        icon: Icon.queue, label: Strings.Playback.Queue.Open.label, size: 18
                    ) {
                        sheet = .queue
                    }
                    .accessibilityIdentifier("player-queue")
                }
                PlayerIconButton(
                    action: .playerUiOptionsOpen,
                    icon: Icon.more, label: Strings.Playback.Options.title, size: 18
                ) {
                    sheet = .options
                }
                .accessibilityIdentifier("player-options")
            }
            .frame(maxWidth: .infinity, alignment: .trailing)
        }
        .padding(.horizontal, Tokens.Spacing.lg)
        .padding(.bottom, Tokens.Spacing.sm)
    }

    private func statusColor(_ tone: StatusTone) -> Color {
        switch tone {
        case .normal: palette.textSecondary
        case .warning: palette.accentText
        case .error: palette.danger
        }
    }

    private func page(_ snapshot: PlayerSnapshot, _ track: QueueTrack, side: CGFloat) -> some View {
        VStack(spacing: 0) {
            Artwork(url: track.artworkURL, size: side)
                .shadow(
                    color: Tokens.Shadow.Cover.color, radius: Tokens.Shadow.Cover.blur / 2,
                    y: Tokens.Shadow.Cover.offsetY
                )
                .padding(.bottom, Tokens.Spacing._2xl)
            VStack(alignment: .leading, spacing: Tokens.Spacing.xs) {
                Text(track.title)
                    .textStyle(.displayL)
                    .foregroundStyle(palette.textPrimary)
                    .lineLimit(2)
                Text(track.artist)
                    .textStyle(.body)
                    .foregroundStyle(palette.textSecondary)
                    .lineLimit(1)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, Tokens.Spacing._2xl)
            .padding(.bottom, Tokens.Spacing.md)
            .accessibilityElement(children: .combine)
            sourceLine(snapshot)
            PlayerScrubber(
                positionMs: snapshot.positionMs,
                durationMs: snapshot.durationMs,
                onSeek: { player.seek(toMs: $0) }
            )
            PlayerVolumeView()
            controls(snapshot, track)
                .padding(.top, Tokens.Spacing.lg)
                .padding(.bottom, Tokens.Spacing._2xl)
        }
        .frame(maxWidth: .infinity)
    }

    @ViewBuilder private func sourceLine(_ snapshot: PlayerSnapshot) -> some View {
        if let from = snapshot.playingFrom {
            if let playlistID = from.playlistID {
                ActionButton(.playerUiSourceOpen) {
                    presentation.openPlaylist(playlistID)
                } label: {
                    Text(from.label)
                        .textStyle(.caption)
                        .foregroundStyle(palette.accentText)
                        .frame(maxWidth: .infinity, minHeight: 44, alignment: .leading)
                }
                .padding(.horizontal, Tokens.Spacing._2xl)
                .accessibilityIdentifier("player-source")
            } else {
                Text(from.label)
                    .textStyle(.caption)
                    .foregroundStyle(palette.textSecondary)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, Tokens.Spacing._2xl)
                    .accessibilityIdentifier("player-source")
            }
        }
        if snapshot.currentUnavailable {
            Text(Strings.Playback.Current.Unavailable.status)
                .textStyle(.caption)
                .foregroundStyle(palette.danger)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, Tokens.Spacing._2xl)
                .accessibilityIdentifier("player-unavailable")
        }
    }

    private func artworkSide(in size: CGSize) -> CGFloat {
        let fitsWidth = size.width - Self.artworkMargin * 2
        let fitsHeight = size.height - Self.controlsAndInfoHeight
        return max(Self.minArtwork, min(fitsWidth, fitsHeight))
    }

    @ViewBuilder
    private func controls(_ snapshot: PlayerSnapshot, _ track: QueueTrack) -> some View {
        if snapshot.phase == .failed {
            failureControls(snapshot)
        } else if track.isPreview {
            playButton(snapshot.control)
        } else {
            HStack(spacing: Tokens.Spacing.md) {
                PlayerIconButton(
                    action: .playerUiShuffleToggle,
                    icon: Icon.shuffle,
                    label: snapshot.shuffled
                        ? Strings.Playback.Shuffle.Disable.label
                        : Strings.Playback.Shuffle.Enable.label,
                    color: snapshot.shuffled ? palette.accent : palette.textTertiary
                ) {
                    player.toggleShuffle()
                }
                .accessibilityIdentifier("player-shuffle")
                PlayerIconButton(
                    action: .playerUiTransportPrevious,
                    icon: Icon.previous, label: Strings.Playback.Transport.PreviousTrack.action,
                    size: 24,
                    color: snapshot.canGoPrevious ? palette.textPrimary : palette.textTertiary
                ) {
                    player.skipPrevious()
                }
                playButton(snapshot.control)
                PlayerIconButton(
                    action: .playerUiTransportNext,
                    icon: Icon.next, label: Strings.Playback.Transport.NextTrack.action,
                    size: 24,
                    color: snapshot.hasNext ? palette.textPrimary : palette.textTertiary
                ) {
                    player.skipNext()
                }
                .disabled(!snapshot.hasNext)
                PlayerIconButton(
                    action: .playerUiRepeatCycle,
                    icon: snapshot.repeatMode == .one ? Icon.repeatOne : Icon.repeatAll,
                    label: snapshot.repeatMode.label,
                    color: snapshot.repeatMode == .off ? palette.textTertiary : palette.accent
                ) {
                    player.cycleRepeat()
                }
                .accessibilityIdentifier("player-repeat")
            }
        }
    }

    private func playButton(_ control: PlayerControl) -> some View {
        ActionButton(control.catalogAction) {
            player.perform(control)
        } label: {
            Image(systemName: control.icon.systemName)
                .font(.system(size: 28, weight: .semibold))
                .foregroundStyle(palette.onAccent)
                .frame(width: Self.playButtonSize, height: Self.playButtonSize)
                .background(palette.accent, in: Circle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(control.label)
        .accessibilityIdentifier("player-control")
    }

    @ViewBuilder private func failureControls(_ snapshot: PlayerSnapshot) -> some View {
        VStack(spacing: Tokens.Spacing.md) {
            Text(snapshot.failure?.message ?? Strings.Playback.Play.Error.failed)
                .textStyle(.body)
                .foregroundStyle(palette.danger)
                .multilineTextAlignment(.center)
                .padding(.horizontal, Tokens.Spacing._2xl)
            if snapshot.control == .retry || snapshot.hasNext {
                ActionButton(
                    snapshot.control.label, action: snapshot.control.catalogAction,
                    perform: { player.perform(snapshot.control) }
                )
                .buttonStyle(PillButtonStyle(kind: .primary))
                .accessibilityIdentifier("player-control")
            }
        }
    }

    @ViewBuilder private func sheetContent(_ sheet: PlayerSheet) -> some View {
        switch sheet {
        case .queue:
            QueueSheet()
        case .lyrics:
            LyricsSheet()
        case .options:
            PlayerOptionsSheet()
        }
    }
}
