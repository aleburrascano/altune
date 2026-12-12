import AltuneIcons
import AltuneTelemetry
import SwiftUI

struct IconGlyph: View {
    let icon: Icon
    var isActive = false

    @Environment(\.palette) private var palette

    var body: some View {
        Image(systemName: icon.systemName)
            .font(.system(size: 18))
            .foregroundStyle(isActive ? palette.accentText : palette.textSecondary)
            .frame(width: Tokens.Size.touchTarget, height: Tokens.Size.touchTarget)
            .contentShape(Rectangle())
    }
}

struct IconButton: View {
    let name: ActionName
    let icon: Icon
    let label: String
    var isActive = false
    let action: @MainActor () -> Void

    var body: some View {
        ActionButton(name, perform: action) {
            IconGlyph(icon: icon, isActive: isActive)
        }
        .buttonStyle(.plain)
        .accessibilityLabel(label)
    }
}
