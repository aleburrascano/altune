import AltuneSearch
import SwiftUI

struct RootView: View {
    @Bindable var model: AuthModel
    let search: SearchFeature
    @Environment(\.palette) private var palette

    var body: some View {
        ZStack {
            palette.canvas.ignoresSafeArea()
            content
        }
    }

    @ViewBuilder private var content: some View {
        switch model.phase {
        case .restoring:
            ProgressView("Restoring your session")
                .textStyle(.body)
                .foregroundStyle(palette.textSecondary)
        case .signedOut:
            SignInView(
                draft: $model.draft,
                submission: model.submission,
                onSubmit: { Task { await model.signIn() } }
            )
        case .signedIn(let user):
            SignedInShell(
                email: user.email,
                signOutMessage: model.signOutMessage,
                search: search,
                onSignOut: { Task { await model.signOut() } }
            )
        case .unavailable(let message):
            EmptyStateView(
                systemImage: "wifi.exclamationmark",
                title: "Can't restore your session",
                message: message,
                actionTitle: "Try again",
                action: { Task { await model.retryRestore() } }
            )
        }
    }
}
