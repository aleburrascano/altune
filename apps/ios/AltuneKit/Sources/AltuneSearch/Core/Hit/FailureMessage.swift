import AltuneShared

package enum FailureMessage {
    package static func text(
        _ failure: RequestFailure, _ failed: (String) -> String
    ) -> String? {
        failure == .cancelled ? nil : failed(failure.reason)
    }
}
