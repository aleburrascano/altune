import AltunePlayback
import SwiftUI

/// The position of the track. Dragging shows where it would land and seeks once, when the
/// finger lifts; VoiceOver's adjustments seek at once.
struct PlayerScrubber: View {
    let positionMs: Int
    let durationMs: Int
    let onSeek: (Int) -> Void

    @State private var dragged: Double?
    @State private var isEditing = false
    @Environment(\.palette) private var palette

    var body: some View {
        VStack(spacing: Tokens.Spacing.xs) {
            Slider(value: value, in: 0...range, onEditingChanged: editingChanged)
                .tint(palette.accent)
                .disabled(durationMs <= 0)
                .accessibilityLabel("Playback position")
                .accessibilityValue(
                    PlaybackDisplay.positionDescription(positionMs: shownMs, durationMs: durationMs)
                )
                .accessibilityIdentifier("player-scrubber")
            HStack {
                Text(PlaybackDisplay.clock(ms: shownMs))
                Spacer()
                Text(PlaybackDisplay.remaining(positionMs: shownMs, durationMs: durationMs))
            }
            .textStyle(.caption)
            .foregroundStyle(palette.textSecondary)
            .accessibilityHidden(true)
        }
        .padding(.horizontal, Tokens.Spacing._2xl)
    }

    private var range: Double {
        Double(max(durationMs, 1))
    }

    private var shownMs: Int {
        Int(dragged ?? Double(positionMs))
    }

    private var value: Binding<Double> {
        Binding(
            get: { min(max(dragged ?? Double(positionMs), 0), range) },
            set: { next in
                if isEditing {
                    dragged = next
                } else {
                    onSeek(Int(next))
                }
            }
        )
    }

    private func editingChanged(_ editing: Bool) {
        isEditing = editing
        guard !editing, let landed = dragged else { return }
        dragged = nil
        onSeek(Int(landed))
    }
}
