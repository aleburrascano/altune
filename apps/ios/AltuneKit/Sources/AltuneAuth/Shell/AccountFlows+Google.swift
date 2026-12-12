import AltuneShared
import AltuneStrings
import AltuneTelemetry
import Foundation

extension AccountFlows {
    @MainActor
    public func continueWithGoogle(
        journey: Journey<OauthStartedStart>?,
        area: EventFailureShownArea,
        authenticate: @MainActor (URL) async throws -> URL?
    ) async -> AccountFormResult {
        let started = journey ?? telemetry.begin { ClientEvent.beginOauthStarted(env: $0) }
        let address: URL
        do {
            address = try await service.googleSignInURL()
        } catch {
            return oauthFailed(
                started, area: area, cause: .browserUnavailable, message: error.userMessage,
                failure: error)
        }
        let callback: URL?
        do {
            callback = try await authenticate(address)
        } catch {
            return oauthFailed(
                started, area: area, cause: .browserUnavailable,
                message: Strings.Account.Oauth.failed, failure: nil)
        }
        guard let callback else {
            telemetry.record(
                ClientEvent.endOauthFinished(journey: started, signedIn: false, cancelled: true))
            return .done
        }
        guard let link = openLink(callback) else {
            return oauthFailed(
                started, area: area, cause: .redirectLost, message: Strings.Account.Oauth.failed,
                failure: nil)
        }
        return await finishGoogle(started, link: link)
    }

    private func finishGoogle(
        _ started: Journey<OauthStartedStart>,
        link: OpenedLink
    ) async -> AccountFormResult {
        let outcome = await spend(link)
        guard let message = link.intent.failureMessage(for: outcome) else {
            telemetry.record(
                ClientEvent.endOauthFinished(journey: started, signedIn: true, cancelled: false))
            return .done
        }
        let cause: EventOauthFinishedFailureCause =
            outcome == .unreachable ? .exchangeFailed : .codeRefused
        telemetry.record(
            ClientEvent.endOauthFinished(
                journey: started, signedIn: false, cancelled: false, failureCause: cause))
        return .failed(message: message)
    }

    private func oauthFailed(
        _ started: Journey<OauthStartedStart>,
        area: EventFailureShownArea,
        cause: EventOauthFinishedFailureCause,
        message: String,
        failure: AuthFailure?
    ) -> AccountFormResult {
        telemetry.record(
            ClientEvent.endOauthFinished(
                journey: started, signedIn: false, cancelled: false, failureCause: cause))
        if let failure {
            telemetry.failureShown(area: area, failure: failure, message: message)
        } else {
            telemetry.failureShown(area: area, cause: .other, message: message)
        }
        return .failed(message: message)
    }
}
