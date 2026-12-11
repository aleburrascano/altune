import AltuneIcons
import SwiftUI

struct CoverTile: View {
    let url: URL?
    let icon: Icon
    let title: String
    let line: String?
    var isRound = false

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(alignment: isRound ? .center : .leading, spacing: Tokens.Spacing.xs) {
            cover
            Text(title)
                .textStyle(.label)
                .foregroundStyle(palette.textPrimary)
                .lineLimit(1)
                .multilineTextAlignment(isRound ? .center : .leading)
            if let line {
                Text(line)
                    .textStyle(.caption)
                    .foregroundStyle(palette.textSecondary)
                    .lineLimit(1)
            }
        }
        .frame(maxWidth: .infinity, alignment: isRound ? .center : .leading)
        .contentShape(Rectangle())
    }

    private var cover: some View {
        Color.clear
            .aspectRatio(1, contentMode: .fit)
            .overlay { image }
            .clipShape(RoundedRectangle(cornerRadius: radius, style: .continuous))
            .accessibilityHidden(true)
    }

    private var radius: CGFloat {
        isRound ? Tokens.Radius.full : Tokens.Radius.sm
    }

    @ViewBuilder private var image: some View {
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
            Image(systemName: icon.systemName)
                .font(.system(size: 32))
                .foregroundStyle(palette.textSecondary)
        }
    }
}
