import SwiftUI

private struct ShellChrome: ViewModifier {
    @Environment(\.palette) private var palette

    func body(content: Content) -> some View {
        content
            .background(palette.canvas)
            .toolbar(.hidden, for: .navigationBar)
            .toolbarBackground(palette.canvas, for: .tabBar)
            .toolbarBackground(.visible, for: .tabBar)
    }
}

extension View {
    func shellChrome() -> some View {
        modifier(ShellChrome())
    }
}
