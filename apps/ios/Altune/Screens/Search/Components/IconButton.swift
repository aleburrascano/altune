import AltuneIcons
import SwiftUI

struct IconButton: View {
    let icon: Icon
    let label: String
    var isActive = false
    let action: () -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        Button(action: action) {
            Image(systemName: icon.systemName)
                .font(.system(size: 18))
                .foregroundStyle(isActive ? palette.accentText : palette.textSecondary)
                .frame(width: Tokens.Size.touchTarget, height: Tokens.Size.touchTarget)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(label)
    }
}
