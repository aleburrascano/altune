import AltuneAuth
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct SetNewPasswordView: View {
    @Binding var draft: NewPasswordDraft
    let submission: FormSubmission
    let onSubmit: @MainActor (Journey<PasswordSubmittedStart>) -> Void

    @Environment(\.palette) private var palette
    @Environment(\.telemetry) private var telemetry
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
                onReturn: submitFromKeyboard
            )
            if showConfirmError, let problem = draft.confirmProblem {
                FieldError(text: problem)
            }
            AuthPrimaryButton(
                title: Strings.Account.NewPassword.action,
                isLoading: submission.isSubmitting,
                isEnabled: draft.canSubmit
            ) { label in
                JourneyActionButton(
                    begin: { ClientEvent.beginPasswordSubmitted(env: $0) },
                    perform: onSubmit,
                    label: { label }
                )
            }
            if let message = submission.failure {
                AuthBanner(tone: .danger, text: message)
            }
        }
    }

    private func submitFromKeyboard() {
        guard draft.canSubmit else { return }
        onSubmit(telemetry.begin { ClientEvent.beginPasswordSubmitted(env: $0) })
    }
}
