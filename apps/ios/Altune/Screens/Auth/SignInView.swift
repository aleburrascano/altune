import AltuneAuth
import SwiftUI

struct SignInView: View {
    @Binding var draft: SignInDraft
    let submission: AuthModel.Submission
    let google: FormSubmission
    let onSubmit: () -> Void
    let onGoogle: () -> Void
    let onSignUp: () -> Void
    let onForgotPassword: () -> Void

    @Environment(\.palette) private var palette
    @FocusState private var focus: AuthField?

    private var isSubmitting: Bool {
        submission == .submitting
    }

    var body: some View {
        AuthHeroLayout(tagline: "Welcome back.") {
            AuthTextField(
                placeholder: "Email",
                text: $draft.email,
                kind: .email,
                field: .email,
                focus: $focus,
                isDisabled: isSubmitting,
                contentType: .username,
                onReturn: { focus = .password }
            )
            AuthTextField(
                placeholder: "Password",
                text: $draft.password,
                kind: .password,
                field: .password,
                focus: $focus,
                isDisabled: isSubmitting,
                submitLabel: .go,
                onReturn: { if draft.canSubmit { onSubmit() } }
            )
            forgotPasswordLink
            if case .failed(let message) = submission {
                AuthBanner(tone: .danger, text: message)
            }
            AuthPrimaryButton(
                title: "Sign in",
                isLoading: isSubmitting,
                isEnabled: draft.canSubmit,
                action: onSubmit
            )
            GoogleSection(
                isPending: google.isSubmitting || isSubmitting,
                failure: google.failure,
                onTap: onGoogle
            )
            AuthLinkRow(question: "No account?", action: "Sign up", onTap: onSignUp)
        }
    }

    private var forgotPasswordLink: some View {
        Button(action: onForgotPassword) {
            Text("Forgot password?")
                .textStyle(.label)
                .foregroundStyle(palette.accentText)
                .frame(minHeight: Tokens.Size.touchTarget)
        }
        .frame(maxWidth: .infinity, alignment: .trailing)
    }
}
