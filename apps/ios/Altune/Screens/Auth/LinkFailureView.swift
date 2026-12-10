import SwiftUI

struct LinkFailureView: View {
    let message: String
    let actionTitle: String
    let onBack: () -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(spacing: Tokens.Spacing.md) {
            Text("This link isn't valid")
                .textStyle(.displayL)
                .foregroundStyle(palette.textPrimary)
                .multilineTextAlignment(.center)
                .accessibilityAddTraits(.isHeader)
            Text(message)
                .textStyle(.body)
                .foregroundStyle(palette.textSecondary)
                .multilineTextAlignment(.center)
            AuthPrimaryButton(title: actionTitle, action: onBack)
                .frame(maxWidth: 420)
        }
        .padding(Tokens.Spacing.lg)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(palette.canvas)
    }
}
