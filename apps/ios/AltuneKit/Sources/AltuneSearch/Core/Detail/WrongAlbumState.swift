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

    public var actionText: String {
        self == .reported
            ? Strings.Search.WrongAlbum.Thanks.status : Strings.Search.WrongAlbum.action
    }
}
