import SwiftUI

struct ScreenScaffold<Content: View>: View {
    let title: String
    @ViewBuilder let content: Content

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.sm) {
            Text(title)
                .textStyle(.displayL)
                .foregroundStyle(palette.textPrimary)
                .padding(.top, Tokens.Spacing.sm)
                .accessibilityAddTraits(.isHeader)
            content
        }
        .padding(.horizontal, Tokens.Spacing.lg)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .background(palette.canvas)
    }
}
