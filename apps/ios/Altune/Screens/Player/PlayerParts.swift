import AltuneIcons
import AltunePlayback
import AltunePlayerWiring
import AltuneTelemetry
import Observation
import SwiftUI

@MainActor
@Observable
final class PlayerPresentation {
    var isFullPlayerOpen = false
    var requestedPlaylistID: String?

    func openPlaylist(_ id: String) {
        requestedPlaylistID = id
        isFullPlayerOpen = false
    }
}

extension PlayerControl {
    var icon: Icon {
        switch self {
        case .pause: Icon.pause
        case .play: Icon.play
        case .replay, .retry: Icon.replay
        case .skip: Icon.next
        }
    }
}

extension PlayerController {
    func perform(_ control: PlayerControl) {
        switch control {
        case .pause: pause()
        case .play: resume()
        case .replay: toggle()
        case .retry: retry()
        case .skip: skipNext()
        }
    }
}

struct PlayerIconButton: View {
    let action: ActionName
    let icon: Icon
    let label: String
    var size: CGFloat = 20
    var color: Color?
    let perform: @MainActor () -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        ActionButton(action, perform: perform) {
            Image(systemName: icon.systemName)
                .font(.system(size: size, weight: .semibold))
                .foregroundStyle(color ?? palette.textPrimary)
                .frame(width: Tokens.Size.touchTarget, height: Tokens.Size.touchTarget)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(label)
    }
}

struct TrackLine: View {
    let track: QueueTrack
    let artworkSize: CGFloat
    var subtitle: String?
    var subtitleColor: Color?

    @Environment(\.palette) private var palette

    var body: some View {
        HStack(spacing: Tokens.Spacing.md) {
            Artwork(url: track.artworkURL, size: artworkSize)
            VStack(alignment: .leading, spacing: Tokens.Spacing._2xs) {
                Text(track.title)
                    .textStyle(.label)
                    .foregroundStyle(palette.textPrimary)
                    .lineLimit(1)
                Text(subtitle ?? track.artist)
                    .textStyle(.caption)
                    .foregroundStyle(subtitleColor ?? palette.textSecondary)
                    .lineLimit(1)
            }
            Spacer(minLength: 0)
        }
    }
}
