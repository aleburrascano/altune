import SwiftUI

struct PillButtonStyle: ButtonStyle {
    enum Kind {
        case primary
        case secondary
    }

    let kind: Kind

    func makeBody(configuration: Configuration) -> some View {
        PillLabel(kind: kind, configuration: configuration)
    }
}

private struct PillLabel: View {
    let kind: PillButtonStyle.Kind
    let configuration: ButtonStyleConfiguration

    @Environment(\.palette) private var palette
    @Environment(\.isEnabled) private var isEnabled

    var body: some View {
        configuration.label
            .textStyle(.label)
            .foregroundStyle(kind == .primary ? palette.onAccent : palette.textPrimary)
            .padding(.horizontal, Tokens.Spacing.lg)
            .frame(minHeight: Tokens.Size.touchTarget)
            .background(kind == .primary ? palette.accent : palette.surface, in: Capsule())
            .overlay(Capsule().stroke(palette.border, lineWidth: kind == .primary ? 0 : 1))
            .opacity(opacity)
            .contentShape(Capsule())
    }

    private var opacity: Double {
        guard isEnabled else { return Tokens.Opacity.disabled }
        return configuration.isPressed ? Tokens.Opacity.pressed : 1
    }
}

struct ChipButtonStyle: ButtonStyle {
    let isSelected: Bool

    func makeBody(configuration: Configuration) -> some View {
        ChipLabel(isSelected: isSelected, configuration: configuration)
    }
}

private struct ChipLabel: View {
    let isSelected: Bool
    let configuration: ButtonStyleConfiguration

    @Environment(\.palette) private var palette

    var body: some View {
        configuration.label
            .textStyle(.label)
            .foregroundStyle(isSelected ? palette.onAccent : palette.textPrimary)
            .padding(.horizontal, Tokens.Spacing.lg)
            .frame(minHeight: Tokens.Size.touchTarget)
            .background(isSelected ? palette.accent : palette.surface, in: Capsule())
            .overlay(Capsule().stroke(palette.border, lineWidth: isSelected ? 0 : 1))
            .opacity(configuration.isPressed ? Tokens.Opacity.pressedSubtle : 1)
            .contentShape(Capsule())
    }
}
