import AltuneAuth
import SwiftUI

struct ForgotPasswordView: View {
    @Binding var draft: RecoveryDraft
    let submission: FormSubmission
    let isSent: Bool
    let onSubmit: () -> Void
    let onBack: () -> Void

    @Environment(\.palette) private var palette
    @FocusState private var focus: AuthField?

    private var showEmailError: Bool {
        !draft.email.isEmpty && draft.emailProblem != nil
    }

    var body: some View {
        if isSent {
            CheckEmailView(tagline: nil, message: AccountFormText.recoverySent, onBack: onBack)
        } else {
            form
        }
    }

    private var form: some View {
        AuthHeroLayout {
            Text("Reset your password")
                .textStyle(.title)
                .foregroundStyle(palette.textPrimary)
                .accessibilityAddTraits(.isHeader)
            Text("Enter your email and we'll send you a link to choose a new password.")
                .textStyle(.label)
                .foregroundStyle(palette.textSecondary)
                .fixedSize(horizontal: false, vertical: true)
            AuthTextField(
                placeholder: "Email",
                text: $draft.email,
                kind: .email,
                field: .email,
                focus: $focus,
                hasError: showEmailError,
                isDisabled: submission.isSubmitting,
                submitLabel: .send,
                onReturn: { if draft.canSubmit { onSubmit() } }
            )
            if showEmailError, let problem = draft.emailProblem {
                FieldError(text: problem)
            }
            AuthPrimaryButton(
                title: "Send reset link",
                isLoading: submission.isSubmitting,
                isEnabled: draft.canSubmit,
                action: onSubmit
            )
            if let message = submission.failure {
                AuthBanner(tone: .danger, text: message)
            }
            AuthLinkRow(action: "Back to sign in", onTap: onBack)
        }
    }
}
