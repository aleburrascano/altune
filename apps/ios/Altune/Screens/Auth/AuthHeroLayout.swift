import AltuneStrings
import SwiftUI

struct AuthHeroLayout<Content: View>: View {
    var tagline: String?
    @ViewBuilder let content: Content

    private static var formMaxWidth: CGFloat { 420 }

    var body: some View {
        GeometryReader { proxy in
            ScrollView {
                VStack(alignment: .leading, spacing: 0) {
                    AuthHero(tagline: tagline)
                    Spacer(minLength: Tokens.Spacing._3xl)
                    VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
                        content
                    }
                }
                .padding(.horizontal, Tokens.Spacing.xl)
                .padding(.top, Tokens.Spacing._4xl)
                .padding(.bottom, Tokens.Spacing.xl)
                .frame(
                    maxWidth: Self.formMaxWidth,
                    minHeight: proxy.size.height,
                    alignment: .topLeading
                )
                .frame(maxWidth: .infinity)
            }
            .scrollBounceBehavior(.basedOnSize)
            .scrollDismissesKeyboard(.interactively)
        }
    }
}

private struct AuthHero: View {
    let tagline: String?

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            EqGlyph()
            Wordmark(size: 34)
            if let tagline {
                Text(tagline)
                    .textStyle(.label)
                    .foregroundStyle(palette.textSecondary)
            }
        }
    }
}

private struct EqGlyph: View {
    private static let barHeights: [CGFloat] = [7, 14, 6, 12, 16]

    @Environment(\.palette) private var palette

    var body: some View {
        HStack(alignment: .bottom, spacing: 3) {
            ForEach(Array(Self.barHeights.enumerated()), id: \.offset) { _, height in
                RoundedRectangle(cornerRadius: 2)
                    .fill(palette.accent)
                    .frame(width: 3, height: height)
            }
        }
        .frame(height: 16, alignment: .bottom)
        .accessibilityHidden(true)
    }
}

struct Wordmark: View {
    let size: CGFloat

    @Environment(\.palette) private var palette

    var body: some View {
        let dot = max(4, (size * 0.13).rounded())
        HStack(alignment: .bottom, spacing: 3) {
            Text(Strings.Common.Brand.title)
                .font(
                    .custom(
                        FontRegistry.postScriptName(forFamily: Tokens.FontFamily.displaySemiBold),
                        fixedSize: size)
                )
                .foregroundStyle(palette.textPrimary)
            Circle()
                .fill(palette.accent)
                .frame(width: dot, height: dot)
                .padding(.bottom, size * 0.2)
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(Strings.Common.Brand.title)
        .accessibilityAddTraits(.isHeader)
    }
}
