import AltuneAPI

enum QueueSourceMapping {
    static func queueSource(_ wire: Components.Schemas.QueueSourceDTO?) -> QueueSource? {
        guard let wire else { return nil }
        switch wire {
        case .library:
            return .library
        case .playlist(let playlist):
            return .playlist(id: playlist.playlistId, name: playlist.name)
        case .search(let search):
            return .search(query: search.query)
        }
    }

    static func request(_ source: QueueSource?) -> Components.Schemas.QueueSourceRequest? {
        switch source {
        case nil:
            return nil
        case .library:
            return .init(kind: .library)
        case .playlist(let id, let name):
            return .init(kind: .playlist, name: name, playlistId: id)
        case .search(let query):
            return .init(kind: .search, query: query)
        }
    }
}
