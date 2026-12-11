import AltuneIcons
import SwiftUI

struct EmptyStateView: View {
    let icon: Icon
    let title: String
    let message: String
    var actionTitle: String?
    var action: (() -> Void)?

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(spacing: Tokens.Spacing.md) {
            Image(systemName: icon.systemName)
                .font(.largeTitle)
                .foregroundStyle(palette.textSecondary)
                .accessibilityHidden(true)
            Text(title)
                .textStyle(.title)
                .foregroundStyle(palette.textPrimary)
                .multilineTextAlignment(.center)
                .accessibilityAddTraits(.isHeader)
            Text(message)
                .textStyle(.body)
                .foregroundStyle(palette.textSecondary)
                .multilineTextAlignment(.center)
            if let actionTitle, let action {
                Button(actionTitle, action: action)
                    .textStyle(.bodyStrong)
                    .frame(minHeight: Tokens.Size.minInteractiveHeight)
            }
        }
        .padding(Tokens.Spacing._2xl)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}
