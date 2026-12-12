import AltunePlayback
import AltunePlayerWiring
import AltuneStrings
import SwiftUI

struct PlayerScrubber: View {
    let positionMs: Int
    let durationMs: Int
    let onSeek: (Int) -> Void

    @State private var dragged: Double?
    @State private var isEditing = false
    @Environment(\.palette) private var palette
    @Environment(\.telemetry) private var telemetry

    var body: some View {
        VStack(spacing: Tokens.Spacing.xs) {
            Slider(value: value, in: 0...range, onEditingChanged: editingChanged)
                .tint(palette.accent)
                .disabled(durationMs <= 0)
                .accessibilityLabel(Strings.Playback.Scrubber.Position.label)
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
                    seek(to: Int(next))
                }
            }
        )
    }

    private func editingChanged(_ editing: Bool) {
        isEditing = editing
        guard !editing, let landed = dragged else { return }
        dragged = nil
        seek(to: Int(landed))
    }

    private func seek(to milliseconds: Int) {
        telemetry.perform(.playerUiSeekSet)
        onSeek(milliseconds)
    }
}
