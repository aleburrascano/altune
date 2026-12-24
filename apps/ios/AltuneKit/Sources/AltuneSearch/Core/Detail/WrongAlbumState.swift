import AltuneShared
import AltuneStrings

public enum WrongAlbumState: Equatable, Sendable {
    case idle
    case sending
    case reported
    case failed(String)

    public var isSending: Bool {
        switch self {
        case .sending:
            return true
        case .idle, .reported, .failed:
            return false
        }
    }

    public var canReport: Bool {
        switch self {
        case .idle, .failed:
            return true
        case .sending, .reported:
            return false
        }
    }

    package var failure: String? {
        guard case .failed(let message) = self else { return nil }
        return message
    }

    package static func after(_ failure: RequestFailure?) -> WrongAlbumState {
        guard let failure else { return .reported }
        return FailureMessage.text(failure, Strings.Search.WrongAlbum.failed(reason:))
            .map(Self.failed) ?? .idle
    }

    public var actionText: String {
        switch self {
        case .reported:
            return Strings.Search.WrongAlbum.Thanks.status
        case .idle, .sending, .failed:
            return Strings.Search.WrongAlbum.action
        }
    }
}
