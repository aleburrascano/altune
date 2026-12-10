import AltuneAuth
import SwiftUI

struct SignInView: View {
    @Binding var draft: SignInDraft
    let submission: AuthModel.Submission
    let onSubmit: () -> Void

    @Environment(\.palette) private var palette
    @FocusState private var focus: Field?

    private enum Field {
        case email
        case password
    }

    private static let formMaxWidth: CGFloat = 420

    private var isSubmitting: Bool {
        submission == .submitting
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: Tokens.Spacing.lg) {
                Text("Sign in to Altune")
                    .textStyle(.displayL)
                    .foregroundStyle(palette.textPrimary)
                    .accessibilityAddTraits(.isHeader)
                emailField
                passwordField
                failureMessage
                submitButton
            }
            .frame(maxWidth: Self.formMaxWidth)
            .padding(Tokens.Spacing._2xl)
            .frame(maxWidth: .infinity)
        }
        .scrollBounceBehavior(.basedOnSize)
        .onChange(of: submission) { _, new in
            if case .failed(let message) = new {
                AccessibilityNotification.Announcement(message).post()
            }
        }
    }

    private var emailField: some View {
        field("Email") {
            TextField("Email", text: $draft.email)
                .textContentType(.username)
                .keyboardType(.emailAddress)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
                .submitLabel(.next)
                .focused($focus, equals: .email)
                .onSubmit { focus = .password }
        }
    }

    private var passwordField: some View {
        field("Password") {
            SecureField("Password", text: $draft.password)
                .textContentType(.password)
                .submitLabel(.go)
                .focused($focus, equals: .password)
                .onSubmit { if draft.canSubmit { onSubmit() } }
        }
    }

    @ViewBuilder private var failureMessage: some View {
        if case .failed(let message) = submission {
            Text(message)
                .textStyle(.label)
                .foregroundStyle(palette.danger)
                .fixedSize(horizontal: false, vertical: true)
        }
    }

    private var submitButton: some View {
        Button(action: onSubmit) {
            HStack(spacing: Tokens.Spacing.sm) {
                if isSubmitting { ProgressView().tint(palette.onAccent) }
                Text(isSubmitting ? "Signing in" : "Sign in")
            }
            .textStyle(.bodyStrong)
            .foregroundStyle(palette.onAccent)
            .frame(maxWidth: .infinity, minHeight: Tokens.Size.minInteractiveHeight)
            .background(palette.accent, in: RoundedRectangle(cornerRadius: Tokens.Radius.md))
        }
        .disabled(!draft.canSubmit || isSubmitting)
        .opacity(draft.canSubmit && !isSubmitting ? 1 : Tokens.Opacity.disabled)
    }

    private func field<Input: View>(
        _ label: String,
        @ViewBuilder input: () -> Input
    ) -> some View {
        VStack(alignment: .leading, spacing: Tokens.Spacing.xs) {
            Text(label)
                .textStyle(.label)
                .foregroundStyle(palette.textSecondary)
                .accessibilityHidden(true)
            input()
                .textStyle(.body)
                .foregroundStyle(palette.textPrimary)
                .padding(.horizontal, Tokens.Spacing.md)
                .frame(minHeight: Tokens.Size.minInteractiveHeight)
                .background(palette.surface, in: RoundedRectangle(cornerRadius: Tokens.Radius.md))
                .overlay(
                    RoundedRectangle(cornerRadius: Tokens.Radius.md)
                        .stroke(palette.border)
                )
                .disabled(isSubmitting)
        }
    }
}
