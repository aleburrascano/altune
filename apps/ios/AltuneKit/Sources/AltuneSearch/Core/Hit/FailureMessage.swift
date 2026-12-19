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

    package static func refresh(after failure: RequestFailure?, shown: String?) -> String? {
        failure == .cancelled ? shown : refresh(failure)
    }

    package static func chosen(_ failures: [RequestFailure?]) -> RequestFailure? {
        let found = failures.compactMap { $0 }
        return found.first { $0 != .cancelled } ?? found.first
    }
}
