import AltuneIcons
import AltuneLibrary
import AltuneSearch
import AltuneStrings
import AltuneTelemetry
import SwiftUI

struct RootView: View {
    @Bindable var model: AuthModel
    let search: SearchFeature
    let library: LibraryFeature
    @Environment(\.palette) private var palette

    var body: some View {
        ZStack {
            palette.canvas.ignoresSafeArea()
            content
                .accessibilityHidden(model.linkFailure != nil)
            if let message = model.linkFailure {
                LinkFailureView(
                    message: message,
                    actionTitle: model.phase == .signedOut
                        ? Strings.Account.BackToSignIn.action
                        : Strings.App.LinkFailure.Proceed.action,
                    onBack: model.dismissLinkFailure
                )
                .screenView(linkFailureScreen)
            }
        }
        .safeAreaInset(edge: .top, spacing: 0) { passwordNotice }
    }

    private var linkFailureScreen: Screen {
        switch model.phase {
        case .signedIn: .linkFailureInSession
        default: .linkFailure
        }
    }

    @ViewBuilder private var passwordNotice: some View {
        if let notice = model.passwordNotice {
            VStack(alignment: .trailing, spacing: Tokens.Spacing.xs) {
                AuthBanner(tone: .info, text: notice)
                ActionButton(
                    Strings.App.PasswordNotice.Dismiss.action,
                    action: .appShellPasswordNoticeDismiss,
                    perform: model.dismissPasswordNotice
                )
                .textStyle(.label)
                .frame(minHeight: Tokens.Size.touchTarget)
            }
            .padding(.horizontal, Tokens.Spacing.lg)
        }
    }

    @ViewBuilder private var content: some View {
        switch model.phase {
        case .restoring:
            ProgressView(Strings.App.Restoring.status)
                .textStyle(.body)
                .foregroundStyle(palette.textSecondary)
        case .signedOut:
            SignedOutFlow(model: model)
        case .signedIn(let user):
            if model.recoveryPending {
                SetNewPasswordFlow(model: model)
            } else {
                SignedInShell(
                    email: user.email,
                    signOutMessage: model.signOutMessage,
                    search: search,
                    library: library,
                    onSignOut: { Task { await model.signOut() } }
                )
            }
        case .unavailable(let message):
            EmptyStateView(
                icon: Icon.offline,
                title: Strings.Account.Session.Restore.failed,
                message: message,
                actionTitle: Strings.Common.Retry.action,
                actionName: .appShellSessionRetry,
                action: { Task { await model.retryRestore() } }
            )
        }
    }
}
