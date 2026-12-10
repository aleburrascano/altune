import SwiftUI
import XCTest

@testable import Altune

@MainActor
final class AuthCaptureTests: CaptureTestCase {
    private static let recoveryLink =
        "altune-native://auth/recovery?token_hash=fixture-hash&type=recovery"
    private static let expiredLink = "altune-native://auth/recovery?error_code=otp_expired"

    private func root(_ services: AppServices) -> some View {
        RootView(model: services.authModel, search: services.search, library: services.library)
            .appEnvironment(services)
    }

    private func backdrop<Content: View>(
        _ services: AppServices,
        @ViewBuilder content: () -> Content
    ) -> some View {
        Backdrop(content: content()).appEnvironment(services)
    }

    private func signedOut() -> AppServices {
        CaptureFixtures.services(AppComposition.signedOutFixture)
    }

    func testCapturesTheSignInScreen() async throws {
        try await capture("sign-in") { _ in
            let services = signedOut()
            await services.authModel.restore()
            return Shot(root(services))
        }
    }

    func testCapturesSignUpAndItsConfirmationNotice() async throws {
        try await capture("sign-up") { _ in
            let services = signedOut()
            return Shot(
                backdrop(services) { SignUpFlow(model: services.authModel, onSignIn: {}) })
        }
        try await capture("sign-up-check-email") { _ in
            let services = signedOut()
            return Shot(
                backdrop(services) {
                    SignUpFlow(
                        model: services.authModel, onSignIn: {}, awaitingConfirmation: true)
                })
        }
    }

    func testCapturesForgotPasswordAndItsSentNotice() async throws {
        try await capture("forgot-password") { _ in
            let services = signedOut()
            return Shot(
                backdrop(services) { ForgotPasswordFlow(model: services.authModel, onBack: {}) })
        }
        try await capture("forgot-password-sent") { _ in
            let services = signedOut()
            return Shot(
                backdrop(services) {
                    ForgotPasswordFlow(model: services.authModel, onBack: {}, isSent: true)
                })
        }
    }

    func testCapturesTheNewPasswordScreenOpenedByARecoveryLink() async throws {
        let url = try link(Self.recoveryLink)
        try await capture("set-new-password") { _ in
            let services = signedOut()
            await services.authModel.restore()
            await services.authModel.handle(url: url)
            await services.authModel.restore()
            return Shot(root(services), ready: { services.authModel.recoveryPending })
        }
    }

    func testCapturesTheNoticeForALinkThatIsNotValid() async throws {
        let url = try link(Self.expiredLink)
        try await capture("invalid-link") { _ in
            let services = signedOut()
            await services.authModel.restore()
            await services.authModel.handle(url: url)
            return Shot(root(services), ready: { services.authModel.linkFailure != nil })
        }
    }

    private func link(_ text: String) throws -> URL {
        try XCTUnwrap(URL(string: text), "\(text) is not a link")
    }
}
