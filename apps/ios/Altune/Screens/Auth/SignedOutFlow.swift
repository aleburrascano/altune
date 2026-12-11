import AltuneAuth
import AltuneStrings
import SwiftUI

struct SignedOutFlow: View {
    @Bindable var model: AuthModel

    @State private var path: [Route] = []
    @State private var google = FormSubmission()

    private enum Route: Hashable {
        case signUp
        case forgotPassword
    }

    var body: some View {
        NavigationStack(path: $path) {
            SignInView(
                draft: $model.draft,
                submission: model.submission,
                google: google,
                onSubmit: { Task { await model.signIn() } },
                onGoogle: { Task { await google.run { await model.continueWithGoogle() } } },
                onSignUp: { path.append(.signUp) },
                onForgotPassword: { path.append(.forgotPassword) }
            )
            .screenView(.signIn)
            .toolbar(.hidden, for: .navigationBar)
            .navigationDestination(for: Route.self) { route in
                destination(route)
                    .toolbar(.hidden, for: .navigationBar)
            }
        }
    }

    @ViewBuilder private func destination(_ route: Route) -> some View {
        switch route {
        case .signUp:
            SignUpFlow(model: model, onSignIn: { path.removeAll() })
        case .forgotPassword:
            ForgotPasswordFlow(model: model, onBack: { path.removeAll() })
        }
    }
}

struct SignUpFlow: View {
    let model: AuthModel
    let onSignIn: () -> Void

    @State private var draft = SignUpDraft()
    @State private var submission = FormSubmission()
    @State private var google = FormSubmission()
    @State private var awaitingConfirmation: Bool

    init(model: AuthModel, onSignIn: @escaping () -> Void, awaitingConfirmation: Bool = false) {
        self.model = model
        self.onSignIn = onSignIn
        _awaitingConfirmation = State(initialValue: awaitingConfirmation)
    }

    var body: some View {
        if awaitingConfirmation {
            CheckEmailView(
                tagline: Strings.Account.CheckEmail.Tagline.title,
                message: Strings.Account.SignUp.Sent.body,
                onBack: onSignIn
            )
            .screenView(.checkEmail)
        } else {
            SignUpView(
                draft: $draft,
                submission: submission,
                google: google,
                onSubmit: submit,
                onGoogle: { Task { await google.run { await model.continueWithGoogle() } } },
                onSignIn: onSignIn
            )
            .screenView(.signUp)
        }
    }

    private func submit() {
        Task {
            await submission.run {
                switch await model.signUp(draft) {
                case .signedIn:
                    return .done
                case .checkEmail:
                    awaitingConfirmation = true
                    return .done
                case .failed(let message):
                    return .failed(message: message)
                }
            }
        }
    }
}

struct ForgotPasswordFlow: View {
    let model: AuthModel
    let onBack: () -> Void

    @State private var draft = RecoveryDraft()
    @State private var submission = FormSubmission()
    @State private var isSent: Bool

    init(model: AuthModel, onBack: @escaping () -> Void, isSent: Bool = false) {
        self.model = model
        self.onBack = onBack
        _isSent = State(initialValue: isSent)
    }

    var body: some View {
        ForgotPasswordView(
            draft: $draft,
            submission: submission,
            isSent: isSent,
            onSubmit: submit,
            onBack: onBack
        )
        .screenView(.forgotPassword)
    }

    private func submit() {
        Task {
            await submission.run {
                let result = await model.requestPasswordReset(draft)
                if result == .done { isSent = true }
                return result
            }
        }
    }
}

struct SetNewPasswordFlow: View {
    let model: AuthModel

    @State private var draft = NewPasswordDraft()
    @State private var submission = FormSubmission()
    @State private var isOpen = true

    var body: some View {
        Group {
            if isOpen {
                SetNewPasswordView(draft: $draft, submission: submission, onSubmit: submit)
                    .screenView(.resetPassword)
            } else {
                LinkFailureView(
                    message: "This reset link has expired. Request a new one.",
                    actionTitle: Strings.Account.BackToSignIn.action,
                    onBack: { Task { await model.signOut() } }
                )
                .screenView(.resetLinkExpired)
            }
        }
        .task { await closeWhenTheWindowEnds() }
    }

    private func closeWhenTheWindowEnds() async {
        guard let window = model.recoveryWindow else { return }
        while window.isOpen(by: model.clock) {
            let remaining = window.remainingMilliseconds(by: model.clock)
            try? await Task.sleep(for: .milliseconds(remaining))
            if Task.isCancelled { return }
        }
        isOpen = false
    }

    private func submit() {
        Task { await submission.run { await model.updatePassword(draft) } }
    }
}
