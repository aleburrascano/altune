import AltuneStrings
import Foundation

public enum QueueSource: Equatable, Sendable {
    case library
    case playlist(id: String, name: String?)
    case search(query: String?)
}

public enum PlayingFrom: Equatable, Sendable {
    case library
    case playlist(id: String, name: String?)

    public init?(_ source: QueueSource?) {
        switch source {
        case .library:
            self = .library
        case .playlist(let id, let name):
            self = .playlist(id: id, name: name)
        case .search, nil:
            return nil
        }
    }

    public var label: String {
        switch self {
        case .library:
            return Strings.Playback.Source.Library.label
        case .playlist(_, let name):
            guard let name = name?.trimmingCharacters(in: .whitespacesAndNewlines),
                !name.isEmpty
            else { return Strings.Playback.Source.UnnamedPlaylist.label }
            return Strings.Playback.Source.Playlist.label(name: name)
        }
    }

    public var playlistID: String? {
        switch self {
        case .library: nil
        case .playlist(let id, _): id
        }
    }
}
