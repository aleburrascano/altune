import AltuneAuth
import AltuneShared
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct SignInView: View {
    @Binding var draft: SignInDraft
    let submission: ActionState<String>
    let google: FormSubmission
    let onSubmit: @MainActor (Journey<SigninSubmittedStart>) -> Void
    let onGoogle: @MainActor (Journey<OauthStartedStart>) -> Void
    let onSignUp: @MainActor () -> Void
    let onForgotPassword: @MainActor () -> Void

    @Environment(\.palette) private var palette
    @Environment(\.telemetry) private var telemetry
    @FocusState private var focus: AuthField?

    private var isSubmitting: Bool {
        submission.isRunning
    }

    var body: some View {
        AuthHeroLayout(tagline: Strings.Account.SignIn.Welcome.title) {
            AuthTextField(
                placeholder: Strings.Account.EmailField.title,
                text: $draft.email,
                kind: .email,
                field: .email,
                focus: $focus,
                isDisabled: isSubmitting,
                contentType: .username,
                onReturn: { focus = .password }
            )
            AuthTextField(
                placeholder: Strings.Account.PasswordField.title,
                text: $draft.password,
                kind: .password,
                field: .password,
                focus: $focus,
                isDisabled: isSubmitting,
                submitLabel: .go,
                onReturn: submitFromKeyboard
            )
            forgotPasswordLink
            if let message = submission.failure {
                AuthBanner(tone: .danger, text: message)
            }
            AuthPrimaryButton(
                title: Strings.Account.SignIn.action,
                isLoading: isSubmitting,
                isEnabled: draft.canSubmit
            ) { label in
                JourneyActionButton(
                    begin: { ClientEvent.beginSigninSubmitted(env: $0) },
                    perform: onSubmit,
                    label: { label }
                )
            }
            GoogleSection(
                isPending: google.isSubmitting || isSubmitting,
                failure: google.failure
            ) { label in
                JourneyActionButton(
                    begin: { ClientEvent.beginOauthStarted(env: $0) },
                    perform: onGoogle,
                    label: { label }
                )
            }
            AuthLinkRow(
                question: Strings.Account.SignIn.Prompt.body,
                action: Strings.Account.SignUp.action
            ) { label in
                ActionButton(.signInSignUpOpen, perform: onSignUp) { label }
            }
        }
    }

    private func submitFromKeyboard() {
        guard draft.canSubmit else { return }
        onSubmit(telemetry.begin { ClientEvent.beginSigninSubmitted(env: $0) })
    }

    private var forgotPasswordLink: some View {
        ActionButton(.signInForgotPasswordOpen, perform: onForgotPassword) {
            Text(Strings.Account.ForgotPassword.action)
                .textStyle(.label)
                .foregroundStyle(palette.accentText)
                .frame(minHeight: Tokens.Size.touchTarget)
        }
        .frame(maxWidth: .infinity, alignment: .trailing)
    }
}
