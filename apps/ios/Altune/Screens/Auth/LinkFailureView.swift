import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct LinkFailureView: View {
    let message: String
    let actionTitle: String
    var leave = ActionName.authLinksFailureLeave
    let onBack: @MainActor () -> Void

    @Environment(\.palette) private var palette

    var body: some View {
        VStack(spacing: Tokens.Spacing.md) {
            Text(Strings.Account.LinkFailed.title)
                .textStyle(.displayL)
                .foregroundStyle(palette.textPrimary)
                .multilineTextAlignment(.center)
                .accessibilityAddTraits(.isHeader)
            Text(message)
                .textStyle(.body)
                .foregroundStyle(palette.textSecondary)
                .multilineTextAlignment(.center)
            AuthPrimaryButton(title: actionTitle) { label in
                ActionButton(leave, perform: onBack) { label }
            }
            .frame(maxWidth: 420)
        }
        .padding(Tokens.Spacing.lg)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(palette.canvas)
    }
}
