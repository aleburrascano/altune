import AltuneStrings
import SwiftUI

struct GoogleLabel: View {
    @Environment(\.palette) private var palette

    var body: some View {
        HStack(spacing: Tokens.Spacing.sm) {
            GoogleMark(size: 16)
            Text(Strings.Account.Google.title)
                .textStyle(.label)
                .foregroundStyle(palette.textPrimary)
        }
        .padding(.horizontal, Tokens.Spacing.lg)
        .frame(minHeight: Tokens.Size.touchTarget)
        .background(palette.surface, in: Capsule())
        .overlay(Capsule().stroke(palette.border))
    }
}

struct GoogleSection<Control: View>: View {
    let isPending: Bool
    let failure: String?
    @ViewBuilder let control: (GoogleLabel) -> Control

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(spacing: Tokens.Spacing.md) {
            HStack(spacing: Tokens.Spacing.md) {
                rule
                Text(Strings.Account.Divider.body)
                    .textStyle(.label)
                    .foregroundStyle(palette.textSecondary)
                rule
            }
            .accessibilityHidden(true)
            control(GoogleLabel())
                .disabled(isPending)
                .opacity(isPending ? Tokens.Opacity.disabled : 1)
                .accessibilityLabel(Strings.Account.Google.action)
            if let failure {
                AuthBanner(tone: .danger, text: failure)
            }
        }
    }

    private var rule: some View {
        Rectangle().fill(palette.border).frame(height: 1)
    }
}

private struct GoogleMark: View {
    let size: CGFloat

    private struct Arc {
        let start: Double
        let end: Double
        let color: Color
    }

    private static let ring = [
        Arc(start: 0, end: 45, color: Color(red: 0.26, green: 0.52, blue: 0.96)),
        Arc(start: 45, end: 135, color: Color(red: 0.20, green: 0.66, blue: 0.33)),
        Arc(start: 135, end: 190, color: Color(red: 0.98, green: 0.74, blue: 0.02)),
        Arc(start: 190, end: 325, color: Color(red: 0.92, green: 0.26, blue: 0.21)),
    ]

    var body: some View {
        let line = size * 0.2
        ZStack {
            ForEach(Array(Self.ring.enumerated()), id: \.offset) { _, arc in
                Circle()
                    .trim(from: arc.start / 360, to: arc.end / 360)
                    .stroke(arc.color, style: StrokeStyle(lineWidth: line))
                    .padding(line / 2)
            }
            Rectangle()
                .fill(Self.ring[0].color)
                .frame(width: size / 2, height: line)
                .offset(x: size / 4)
        }
        .frame(width: size, height: size)
        .accessibilityHidden(true)
    }
}
