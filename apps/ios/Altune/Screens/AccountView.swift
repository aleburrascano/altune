import SwiftUI

struct AccountView: View {
    let email: String?
    let message: String?
    let onSignOut: () -> Void

    @Environment(\.palette) private var palette
    @State private var confirmingSignOut = false

    var body: some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
            VStack(alignment: .leading, spacing: Tokens.Spacing.xs) {
                Text("Signed in as")
                    .textStyle(.label)
                    .foregroundStyle(palette.textSecondary)
                Text(email ?? "Your account")
                    .textStyle(.bodyStrong)
                    .foregroundStyle(palette.textPrimary)
            }
            .accessibilityElement(children: .combine)

            if let message {
                Text(message)
                    .textStyle(.label)
                    .foregroundStyle(palette.danger)
            }

            Button("Sign out", role: .destructive) { confirmingSignOut = true }
                .textStyle(.bodyStrong)
                .frame(minHeight: Tokens.Size.minInteractiveHeight)
            Spacer()
        }
        .padding(Tokens.Spacing._2xl)
        .frame(maxWidth: .infinity, alignment: .leading)
        .confirmationDialog("Sign out of Altune?", isPresented: $confirmingSignOut) {
            Button("Sign out", role: .destructive, action: onSignOut)
        }
    }
}
