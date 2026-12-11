import AltuneAuth
import AltuneStrings
import SwiftUI

struct SetNewPasswordView: View {
    @Binding var draft: NewPasswordDraft
    let submission: FormSubmission
    let onSubmit: () -> Void

    @Environment(\.palette) private var palette
    @FocusState private var focus: AuthField?

    private var showConfirmError: Bool {
        !draft.confirm.isEmpty && draft.confirmProblem != nil
    }

    var body: some View {
        AuthHeroLayout {
            Text(Strings.Account.NewPassword.title)
                .textStyle(.title)
                .foregroundStyle(palette.textPrimary)
                .accessibilityAddTraits(.isHeader)
            AuthTextField(
                placeholder: Strings.Account.NewPasswordField.title,
                text: $draft.password,
                kind: .newPassword,
                field: .password,
                focus: $focus,
                isDisabled: submission.isSubmitting,
                onReturn: { focus = .confirm }
            )
            AuthTextField(
                placeholder: Strings.Account.ConfirmNewPasswordField.title,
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
            AuthPrimaryButton(
                title: Strings.Account.NewPassword.action,
                isLoading: submission.isSubmitting,
                isEnabled: draft.canSubmit,
                action: onSubmit
            )
            if let message = submission.failure {
                AuthBanner(tone: .danger, text: message)
            }
        }
    }
}
