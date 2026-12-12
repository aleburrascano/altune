import AltuneAuth
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct ForgotPasswordView: View {
    @Binding var draft: RecoveryDraft
    let submission: FormSubmission
    let isSent: Bool
    let onSubmit: @MainActor (Journey<RecoverSubmittedStart>) -> Void
    let onBack: @MainActor () -> Void

    @Environment(\.palette) private var palette
    @Environment(\.telemetry) private var telemetry
    @FocusState private var focus: AuthField?

    private var showEmailError: Bool {
        !draft.email.isEmpty && draft.emailProblem != nil
    }

    var body: some View {
        if isSent {
            CheckEmailView(
                tagline: nil,
                message: Strings.Account.ResetRequest.Sent.body,
                leave: .passwordRecoverySignInOpen,
                onBack: onBack)
        } else {
            form
        }
    }

    private var form: some View {
        AuthHeroLayout {
            Text(Strings.Account.ResetRequest.title)
                .textStyle(.title)
                .foregroundStyle(palette.textPrimary)
                .accessibilityAddTraits(.isHeader)
            Text(Strings.Account.ResetRequest.body)
                .textStyle(.label)
                .foregroundStyle(palette.textSecondary)
                .fixedSize(horizontal: false, vertical: true)
            AuthTextField(
                placeholder: Strings.Account.EmailField.title,
                text: $draft.email,
                kind: .email,
                field: .email,
                focus: $focus,
                hasError: showEmailError,
                isDisabled: submission.isSubmitting,
                submitLabel: .send,
                onReturn: submitFromKeyboard
            )
            if showEmailError, let problem = draft.emailProblem {
                FieldError(text: problem)
            }
            AuthPrimaryButton(
                title: Strings.Account.ResetRequest.action,
                isLoading: submission.isSubmitting,
                isEnabled: draft.canSubmit
            ) { label in
                JourneyActionButton(
                    begin: { ClientEvent.beginRecoverSubmitted(env: $0) },
                    perform: onSubmit,
                    label: { label }
                )
            }
            if let message = submission.failure {
                AuthBanner(tone: .danger, text: message)
            }
            AuthLinkRow(action: Strings.Account.BackToSignIn.action) { label in
                ActionButton(.passwordRecoverySignInOpen, perform: onBack) { label }
            }
        }
    }

    private func submitFromKeyboard() {
        guard draft.canSubmit else { return }
        onSubmit(telemetry.begin { ClientEvent.beginRecoverSubmitted(env: $0) })
    }
}
