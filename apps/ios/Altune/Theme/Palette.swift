import SwiftUI

struct Palette: Sendable {
    let canvas: Color
    let surface: Color
    let border: Color
    let textPrimary: Color
    let textSecondary: Color
    let textTertiary: Color
    let accent: Color
    let accentText: Color
    let onAccent: Color
    let danger: Color

    static let dark = Palette(
        canvas: Tokens.Color.Dark.canvas,
        surface: Tokens.Color.Dark.surface1,
        border: Tokens.Color.Dark.border,
        textPrimary: Tokens.Color.Dark.textPrimary,
        textSecondary: Tokens.Color.Dark.textSecondary,
        textTertiary: Tokens.Color.Dark.textTertiary,
        accent: Tokens.Color.Dark.accent,
        accentText: Tokens.Color.Dark.accentText,
        onAccent: Tokens.Color.Dark.onAccent,
        danger: Tokens.Color.Dark.danger
    )

    static let light = Palette(
        canvas: Tokens.Color.Light.canvas,
        surface: Tokens.Color.Light.surface1,
        border: Tokens.Color.Light.border,
        textPrimary: Tokens.Color.Light.textPrimary,
        textSecondary: Tokens.Color.Light.textSecondary,
        textTertiary: Tokens.Color.Light.textTertiary,
        accent: Tokens.Color.Light.accent,
        accentText: Tokens.Color.Light.accentText,
        onAccent: Tokens.Color.Light.onAccent,
        danger: Tokens.Color.Light.danger
    )
}

extension Palette {
    init(colorScheme: ColorScheme) {
        self = colorScheme == .dark ? .dark : .light
    }
}

private struct PaletteKey: EnvironmentKey {
    static let defaultValue = Palette.dark
}

extension EnvironmentValues {
    var palette: Palette {
        get { self[PaletteKey.self] }
        set { self[PaletteKey.self] = newValue }
    }
}

private struct ThemedModifier: ViewModifier {
    @Environment(\.colorScheme) private var colorScheme

    func body(content: Content) -> some View {
        let palette = Palette(colorScheme: colorScheme)
        content
            .environment(\.palette, palette)
            .tint(palette.accent)
    }
}

extension View {
    func themed() -> some View {
        modifier(ThemedModifier())
    }
}
