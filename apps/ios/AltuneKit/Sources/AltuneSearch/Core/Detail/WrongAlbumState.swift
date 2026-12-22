import AltuneShared
import AltuneStrings

package enum WrongAlbumState: Equatable, Sendable {
    case idle
    case sending
    case reported

    package var isSending: Bool {
        self == .sending
    }

    package var canReport: Bool {
        self == .idle
    }

    package static func after(_ failure: RequestFailure?) -> WrongAlbumState {
        failure == nil ? .reported : .idle
    }

    package static func message(_ failure: RequestFailure?) -> String? {
        failure.flatMap { FailureMessage.text($0, Strings.Search.WrongAlbum.failed(reason:)) }
    }

    package var actionText: String {
        self == .reported
            ? Strings.Search.WrongAlbum.Thanks.status : Strings.Search.WrongAlbum.action
    }
}
