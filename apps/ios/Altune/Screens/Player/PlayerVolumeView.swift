import AltuneIcons
import AltuneStrings
import MediaPlayer
import SwiftUI

struct PlayerVolumeView: View {
    private static let sliderHeight: CGFloat = 34

    @Environment(\.palette) private var palette

    var body: some View {
        HStack(spacing: Tokens.Spacing.sm) {
            Image(systemName: Icon.volumeLow.systemName)
                .foregroundStyle(palette.textTertiary)
                .accessibilityHidden(true)
            SystemVolumeSlider(tint: palette.accent)
                .frame(height: Self.sliderHeight)
                .accessibilityLabel(Strings.Playback.Volume.title)
                .accessibilityIdentifier("player-volume")
            Image(systemName: Icon.volumeHigh.systemName)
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
