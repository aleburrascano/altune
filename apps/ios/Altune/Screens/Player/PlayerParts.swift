import AltunePlayback
import Observation
import SwiftUI

/// Whether the full player is open. The mini player opens it, and the shell shows it.
@MainActor
@Observable
final class PlayerPresentation {
    var isFullPlayerOpen = false
}

extension PlayerControl {
    var systemImage: String {
        switch self {
        case .pause: "pause.fill"
        case .play: "play.fill"
        case .replay, .retry: "arrow.counterclockwise"
        case .skip: "forward.fill"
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
    let systemImage: String
    let label: String
    var size: CGFloat = 20
    var color: Color?
    let action: () -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        Button(action: action) {
            Image(systemName: systemImage)
                .font(.system(size: size, weight: .semibold))
                .foregroundStyle(color ?? palette.textPrimary)
                .frame(width: Tokens.Size.touchTarget, height: Tokens.Size.touchTarget)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(label)
    }
}

/// A track's artwork with its title and artist, as a queue row and the mini player show it.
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
