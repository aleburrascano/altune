import AltuneShared
import AltuneStrings

package enum FailureMessage {
    package static func text(
        _ failure: RequestFailure, _ failed: (String) -> String
    ) -> String? {
        failure == .cancelled ? nil : failed(failure.reason)
    }

    package static func refresh(_ failure: RequestFailure?) -> String? {
        failure.flatMap { text($0, Strings.Search.Refresh.failed(reason:)) }
    }
}
