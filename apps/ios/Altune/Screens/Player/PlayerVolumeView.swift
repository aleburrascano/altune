import MediaPlayer
import SwiftUI

/// The device volume: the system's own slider, so the hardware buttons and this one are the
/// same control (the player does not keep a volume of its own).
struct PlayerVolumeView: View {
    private static let sliderHeight: CGFloat = 34

    @Environment(\.palette) private var palette

    var body: some View {
        HStack(spacing: Tokens.Spacing.sm) {
            Image(systemName: "speaker.fill")
                .foregroundStyle(palette.textTertiary)
                .accessibilityHidden(true)
            SystemVolumeSlider(tint: palette.accent)
                .frame(height: Self.sliderHeight)
                .accessibilityLabel("Volume")
                .accessibilityIdentifier("player-volume")
            Image(systemName: "speaker.wave.3.fill")
                .foregroundStyle(palette.textTertiary)
                .accessibilityHidden(true)
        }
        .padding(.horizontal, Tokens.Spacing._2xl)
        .frame(minHeight: Tokens.Size.touchTarget)
    }
}

private struct SystemVolumeSlider: UIViewRepresentable {
    let tint: Color

    func makeUIView(context: Context) -> MPVolumeView {
        MPVolumeView(frame: .zero)
    }

    func updateUIView(_ view: MPVolumeView, context: Context) {
        view.tintColor = UIColor(tint)
    }
}
