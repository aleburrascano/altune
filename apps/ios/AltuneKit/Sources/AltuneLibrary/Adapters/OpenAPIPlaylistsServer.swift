import AltuneAPI
import AltuneShared

struct OpenAPIPlaylistsServer: PlaylistsServer {
    let api: LibraryAPI

    func list(_ request: PlaylistListRequest) async throws(RequestFailure) -> GroupPage<Playlist> {
        let sort: Operations.GetV1Playlists.Input.Query.SortPayload =
            request.sort == .alphabetical ? .az : .recent
        let input = Operations.GetV1Playlists.Input(
            query: .init(
                limit: request.limit,
                offset: request.offset > 0 ? request.offset : nil,
                sort: sort
            )
        )
        let wire = try await api.call { try await api.client.getV1Playlists(input).ok.body.json }
        return GroupPage(items: wire.items.map(WireMapping.playlist), total: wire.total)
    }

    func detail(id: String) async throws(RequestFailure) -> PlaylistDetail {
        let input = Operations.GetV1PlaylistsPlaylistId.Input(path: .init(playlistId: id))
        let wire = try await api.call {
            try await api.client.getV1PlaylistsPlaylistId(input).ok.body.json
        }
        return WireMapping.detail(wire)
    }

    func create(name: String, idempotencyKey: String) async throws(RequestFailure) -> Playlist {
        let input = Operations.PostV1Playlists.Input(
            headers: .init(idempotencyKey: idempotencyKey),
            body: .json(.init(name: name))
        )
        let wire = try await api.call {
            let output = try await api.client.postV1Playlists(input)
            switch output {
            case .created(let created):
                return try created.body.json
            default:
                return try output.ok.body.json
            }
        }
        return WireMapping.playlist(wire)
    }

    func rename(id: String, to name: String) async throws(RequestFailure) -> Playlist {
        let input = Operations.PatchV1PlaylistsPlaylistId.Input(
            path: .init(playlistId: id),
            body: .json(.init(name: name))
        )
        let wire = try await api.call {
            try await api.client.patchV1PlaylistsPlaylistId(input).ok.body.json
        }
        return WireMapping.playlist(wire)
    }

    func delete(id: String) async throws(RequestFailure) {
        let input = Operations.DeleteV1PlaylistsPlaylistId.Input(path: .init(playlistId: id))
        _ = try await api.call {
            try await api.client.deleteV1PlaylistsPlaylistId(input).noContent
        }
    }

    func addTracks(
        _ trackIDs: [String],
        to playlistID: String
    ) async throws(RequestFailure) -> AddOutcome {
        if trackIDs.count == 1, let only = trackIDs.first {
            return try await addOne(only, to: playlistID)
        }
        let input = Operations.PostV1PlaylistsPlaylistIdTracksBatch.Input(
            path: .init(playlistId: playlistID),
            body: .json(.init(trackIds: trackIDs))
        )
        let wire = try await api.call {
            try await api.client.postV1PlaylistsPlaylistIdTracksBatch(input).ok.body.json
        }
        return AddOutcome(added: wire.added, skipped: wire.skipped)
    }

    func removeTracks(
        _ trackIDs: [String],
        from playlistID: String
    ) async throws(RequestFailure) -> Int {
        if trackIDs.count == 1, let only = trackIDs.first {
            try await removeOne(only, from: playlistID)
            return 1
        }
        let input = Operations.DeleteV1PlaylistsPlaylistIdTracks.Input(
            path: .init(playlistId: playlistID),
            body: .json(.init(trackIds: trackIDs))
        )
        return try await api.call {
            try await api.client.deleteV1PlaylistsPlaylistIdTracks(input).ok.body.json.removed
        }
    }

    func reorder(
        _ trackIDs: [String],
        in playlistID: String
    ) async throws(RequestFailure) {
        let input = Operations.PatchV1PlaylistsPlaylistIdTracksReorder.Input(
            path: .init(playlistId: playlistID),
            body: .json(.init(trackIds: trackIDs))
        )
        _ = try await api.call {
            try await api.client.patchV1PlaylistsPlaylistIdTracksReorder(input).noContent
        }
    }

    private func addOne(
        _ trackID: String,
        to playlistID: String
    ) async throws(RequestFailure) -> AddOutcome {
        let input = Operations.PostV1PlaylistsPlaylistIdTracks.Input(
            path: .init(playlistId: playlistID),
            body: .json(.init(trackId: trackID))
        )
        do {
            _ = try await api.call {
                try await api.client.postV1PlaylistsPlaylistIdTracks(input).noContent
            }
        } catch {
            guard error == .refused(.conflict) else { throw error }
            return AddOutcome(added: 0, skipped: 1)
        }
        return AddOutcome(added: 1, skipped: 0)
    }

    private func removeOne(
        _ trackID: String,
        from playlistID: String
    ) async throws(RequestFailure) {
        let input = Operations.DeleteV1PlaylistsPlaylistIdTracksTrackId.Input(
            path: .init(playlistId: playlistID, trackId: trackID)
        )
        _ = try await api.call {
            try await api.client.deleteV1PlaylistsPlaylistIdTracksTrackId(input).noContent
        }
    }
}
