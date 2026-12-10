import AltuneAuth
import SwiftUI

struct SignUpView: View {
    @Binding var draft: SignUpDraft
    let submission: FormSubmission
    let google: FormSubmission
    let onSubmit: () -> Void
    let onGoogle: () -> Void
    let onSignIn: () -> Void

    @FocusState private var focus: AuthField?

    private var showEmailError: Bool {
        !draft.email.isEmpty && draft.emailProblem != nil
    }

    private var showConfirmError: Bool {
        !draft.confirm.isEmpty && draft.confirmProblem != nil
    }

    var body: some View {
        AuthHeroLayout(tagline: "Every track you own, in one place.") {
            AuthTextField(
                placeholder: "Email",
                text: $draft.email,
                kind: .email,
                field: .email,
                focus: $focus,
                hasError: showEmailError,
                isDisabled: submission.isSubmitting,
                onReturn: { focus = .password }
            )
            if showEmailError, let problem = draft.emailProblem {
                FieldError(text: problem)
            }
            AuthTextField(
                placeholder: "Password",
                text: $draft.password,
                kind: .newPassword,
                field: .password,
                focus: $focus,
                isDisabled: submission.isSubmitting,
                onReturn: { focus = .confirm }
            )
            AuthTextField(
                placeholder: "Confirm password",
                text: $draft.confirm,
                kind: .newPassword,
                field: .confirm,
                focus: $focus,
                hasError: showConfirmError,
                isDisabled: submission.isSubmitting,
                submitLabel: .go,
                onReturn: { if draft.canSubmit { onSubmit() } }
            )
            if showConfirmError, let problem = draft.confirmProblem {
                FieldError(text: problem)
            }
            if let message = submission.failure {
                AuthBanner(tone: .danger, text: message)
            }
            AuthPrimaryButton(
                title: "Sign up",
                isLoading: submission.isSubmitting,
                isEnabled: draft.canSubmit,
                action: onSubmit
            )
            GoogleSection(
                isPending: google.isSubmitting || submission.isSubmitting,
                failure: google.failure,
                onTap: onGoogle
            )
            AuthLinkRow(question: "Have an account?", action: "Sign in", onTap: onSignIn)
        }
    }
}
