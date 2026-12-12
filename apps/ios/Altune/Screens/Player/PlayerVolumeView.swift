import AltuneIcons
import AltunePlayerWiring
import AltuneStrings
import MediaPlayer
import SwiftUI

struct PlayerVolumeView: View {
    private static let sliderHeight: CGFloat = 34

    @Environment(\.palette) private var palette
    @Environment(\.telemetry) private var telemetry

    var body: some View {
        HStack(spacing: Tokens.Spacing.sm) {
            Image(systemName: Icon.volumeLow.systemName)
                .foregroundStyle(palette.textTertiary)
                .accessibilityHidden(true)
            SystemVolumeSlider(
                tint: palette.accent,
                onRelease: { telemetry.perform(.rateSleepVolumeVolumeSet) }
            )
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

private final class ReleaseReportingVolumeView: MPVolumeView {
    var onRelease: (@MainActor () -> Void)?
    private weak var attached: UISlider?

    override func layoutSubviews() {
        super.layoutSubviews()
        guard let slider = subviews.compactMap({ $0 as? UISlider }).first,
            slider !== attached
        else { return }
        attached = slider
        let released = UIAction { [weak self] _ in self?.onRelease?() }
        slider.addAction(released, for: [.touchUpInside, .touchUpOutside])
    }
}

private struct SystemVolumeSlider: UIViewRepresentable {
    let tint: Color
    let onRelease: @MainActor () -> Void

    func makeUIView(context: Context) -> ReleaseReportingVolumeView {
        ReleaseReportingVolumeView(frame: .zero)
    }

    func updateUIView(_ view: ReleaseReportingVolumeView, context: Context) {
        view.tintColor = UIColor(tint)
        view.onRelease = onRelease
    }
}
