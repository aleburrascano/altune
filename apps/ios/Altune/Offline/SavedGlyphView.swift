import AltuneIcons
import AltuneOffline
import SwiftUI

struct SavedGlyphView: View {
    static let size: CGFloat = 14

    let trackID: String

    @Environment(\.offline) private var offline
    @Environment(\.palette) private var palette

    var body: some View {
        if let glyph = offline?.display(for: trackID).glyph {
            Image(systemName: symbol(glyph).systemName)
                .font(.system(size: Self.size))
                .foregroundStyle(color(glyph))
                .accessibilityLabel(glyph.label)
                .accessibilityIdentifier("saved-glyph-\(trackID)")
        }
    }

    private func symbol(_ glyph: SavedGlyph) -> Icon {
        switch glyph {
        case .downloaded: Icon.checkCircle
        case .downloading: Icon.download
        case .failed: Icon.errorCircle
        }
    }

    private func color(_ glyph: SavedGlyph) -> Color {
        switch glyph {
        case .downloaded: palette.accentText
        case .downloading: palette.textTertiary
        case .failed: palette.danger
        }
    }
}
