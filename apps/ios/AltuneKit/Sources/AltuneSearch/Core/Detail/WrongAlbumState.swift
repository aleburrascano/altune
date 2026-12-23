import AltuneShared
import AltuneStrings

public enum WrongAlbumState: Equatable, Sendable {
    case idle
    case sending
    case reported

    public var isSending: Bool {
        self == .sending
    }

    public var canReport: Bool {
        self == .idle
    }

    package static func after(_ failure: RequestFailure?) -> WrongAlbumState {
        failure == nil ? .reported : .idle
    }

    package static func message(_ failure: RequestFailure?) -> String? {
        failure.flatMap { FailureMessage.text($0, Strings.Search.WrongAlbum.failed(reason:)) }
    }

    public var actionText: String {
        self == .reported
            ? Strings.Search.WrongAlbum.Thanks.status : Strings.Search.WrongAlbum.action
    }
}
