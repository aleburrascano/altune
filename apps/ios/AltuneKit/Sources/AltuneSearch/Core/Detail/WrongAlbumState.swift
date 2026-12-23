import AltuneShared
import AltuneStrings

package enum WrongAlbumState: Equatable, Sendable {
    case idle
    case sending
    case reported

    package var isSending: Bool {
        switch self {
        case .sending:
            return true
        case .idle, .reported:
            return false
        }
    }

    package var canReport: Bool {
        switch self {
        case .idle:
            return true
        case .sending, .reported:
            return false
        }
    }

    package static func after(_ failure: RequestFailure?) -> WrongAlbumState {
        failure == nil ? .reported : .idle
    }

    package static func message(_ failure: RequestFailure?) -> String? {
        failure.flatMap { FailureMessage.text($0, Strings.Search.WrongAlbum.failed(reason:)) }
    }

    package var actionText: String {
        switch self {
        case .reported:
            return Strings.Search.WrongAlbum.Thanks.status
        case .idle, .sending:
            return Strings.Search.WrongAlbum.action
        }
    }
}
