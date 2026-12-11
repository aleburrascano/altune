import AltuneAuth
import AltuneStrings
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
        AuthHeroLayout(tagline: Strings.Account.SignUp.Pitch.title) {
            AuthTextField(
                placeholder: Strings.Account.EmailField.title,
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
                placeholder: Strings.Account.PasswordField.title,
                text: $draft.password,
                kind: .newPassword,
                field: .password,
                focus: $focus,
                isDisabled: submission.isSubmitting,
                onReturn: { focus = .confirm }
            )
            AuthTextField(
                placeholder: Strings.Account.ConfirmPasswordField.title,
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
                title: Strings.Account.SignUp.action,
                isLoading: submission.isSubmitting,
                isEnabled: draft.canSubmit,
                action: onSubmit
            )
            GoogleSection(
                isPending: google.isSubmitting || submission.isSubmitting,
                failure: google.failure,
                onTap: onGoogle
            )
            AuthLinkRow(
                question: Strings.Account.SignUp.Prompt.body,
                action: Strings.Account.SignIn.action,
                onTap: onSignIn)
        }
    }
}
