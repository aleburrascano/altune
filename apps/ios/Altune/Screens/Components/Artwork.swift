import AltuneIcons
import SwiftUI

struct Artwork: View {
    let url: URL?
    let size: CGFloat
    var isRound = false

    @Environment(\.palette) private var palette

    var body: some View {
        content
            .frame(width: size, height: size)
            .clipShape(RoundedRectangle(cornerRadius: cornerRadius, style: .continuous))
            .accessibilityHidden(true)
    }

    private var cornerRadius: CGFloat {
        isRound ? size / 2 : Tokens.Radius.md
    }

    @ViewBuilder private var content: some View {
        if let url {
            AsyncImage(url: url) { phase in
                if let image = phase.image {
                    image.resizable().scaledToFill()
                } else {
                    placeholder
                }
            }
        } else {
            placeholder
        }
    }

    private var placeholder: some View {
        ZStack {
            palette.surface
            Image(systemName: (isRound ? Icon.artistFilled : Icon.track).systemName)
                .font(.system(size: size / 3))
                .foregroundStyle(palette.textSecondary)
        }
    }
}
