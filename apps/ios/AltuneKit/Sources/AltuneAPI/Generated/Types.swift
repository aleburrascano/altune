#if compiler(>=6.4)
@diagnose(UnusedImportAccess, as: ignored)
#endif
@_spi(Generated) public import OpenAPIRuntime
#if compiler(>=6.4)
@diagnose(UnusedImportAccess, as: ignored)
#endif
public import Foundation
public protocol APIProtocol: Sendable {
    func postAuthV1Logout(_ input: Operations.PostAuthV1Logout.Input) async throws -> Operations.PostAuthV1Logout.Output
    func postAuthV1Recover(_ input: Operations.PostAuthV1Recover.Input) async throws -> Operations.PostAuthV1Recover.Output
    func postAuthV1Signup(_ input: Operations.PostAuthV1Signup.Input) async throws -> Operations.PostAuthV1Signup.Output
    func postAuthV1Token(_ input: Operations.PostAuthV1Token.Input) async throws -> Operations.PostAuthV1Token.Output
    func getAuthV1User(_ input: Operations.GetAuthV1User.Input) async throws -> Operations.GetAuthV1User.Output
    func putAuthV1User(_ input: Operations.PutAuthV1User.Input) async throws -> Operations.PutAuthV1User.Output
    func getAuthV1Verify(_ input: Operations.GetAuthV1Verify.Input) async throws -> Operations.GetAuthV1Verify.Output
    func postAuthV1Verify(_ input: Operations.PostAuthV1Verify.Input) async throws -> Operations.PostAuthV1Verify.Output
    func postV1AudioUrls(_ input: Operations.PostV1AudioUrls.Input) async throws -> Operations.PostV1AudioUrls.Output
    func getV1DiscoveryAlbumsProviderExternalIdTracks(_ input: Operations.GetV1DiscoveryAlbumsProviderExternalIdTracks.Input) async throws -> Operations.GetV1DiscoveryAlbumsProviderExternalIdTracks.Output
    func getV1DiscoveryArtistsProviderExternalIdContent(_ input: Operations.GetV1DiscoveryArtistsProviderExternalIdContent.Input) async throws -> Operations.GetV1DiscoveryArtistsProviderExternalIdContent.Output
    func getV1DiscoveryArtistsProviderExternalIdUnreleased(_ input: Operations.GetV1DiscoveryArtistsProviderExternalIdUnreleased.Input) async throws -> Operations.GetV1DiscoveryArtistsProviderExternalIdUnreleased.Output
    func getV1DiscoveryEnrichment(_ input: Operations.GetV1DiscoveryEnrichment.Input) async throws -> Operations.GetV1DiscoveryEnrichment.Output
    func getV1DiscoveryEnrichmentDeezer(_ input: Operations.GetV1DiscoveryEnrichmentDeezer.Input) async throws -> Operations.GetV1DiscoveryEnrichmentDeezer.Output
    func postV1DiscoveryEvents(_ input: Operations.PostV1DiscoveryEvents.Input) async throws -> Operations.PostV1DiscoveryEvents.Output
    func getV1DiscoveryFavorites(_ input: Operations.GetV1DiscoveryFavorites.Input) async throws -> Operations.GetV1DiscoveryFavorites.Output
    func putV1DiscoveryFavorites(_ input: Operations.PutV1DiscoveryFavorites.Input) async throws -> Operations.PutV1DiscoveryFavorites.Output
    func deleteV1DiscoveryFavorites(_ input: Operations.DeleteV1DiscoveryFavorites.Input) async throws -> Operations.DeleteV1DiscoveryFavorites.Output
    func getV1DiscoveryLyrics(_ input: Operations.GetV1DiscoveryLyrics.Input) async throws -> Operations.GetV1DiscoveryLyrics.Output
    func getV1DiscoverySearch(_ input: Operations.GetV1DiscoverySearch.Input) async throws -> Operations.GetV1DiscoverySearch.Output
    func getV1DiscoverySearchHistory(_ input: Operations.GetV1DiscoverySearchHistory.Input) async throws -> Operations.GetV1DiscoverySearchHistory.Output
    func postV1DiscoverySearchHistory(_ input: Operations.PostV1DiscoverySearchHistory.Input) async throws -> Operations.PostV1DiscoverySearchHistory.Output
    func deleteV1DiscoverySearchHistory(_ input: Operations.DeleteV1DiscoverySearchHistory.Input) async throws -> Operations.DeleteV1DiscoverySearchHistory.Output
    func getV1DiscoverySuggest(_ input: Operations.GetV1DiscoverySuggest.Input) async throws -> Operations.GetV1DiscoverySuggest.Output
    func getV1DiscoveryTracksProviderExternalIdRelated(_ input: Operations.GetV1DiscoveryTracksProviderExternalIdRelated.Input) async throws -> Operations.GetV1DiscoveryTracksProviderExternalIdRelated.Output
    func getV1DiscoveryUnreleasedSearch(_ input: Operations.GetV1DiscoveryUnreleasedSearch.Input) async throws -> Operations.GetV1DiscoveryUnreleasedSearch.Output
    func getV1Downloads(_ input: Operations.GetV1Downloads.Input) async throws -> Operations.GetV1Downloads.Output
    func getV1Events(_ input: Operations.GetV1Events.Input) async throws -> Operations.GetV1Events.Output
    func getV1LibraryAlbums(_ input: Operations.GetV1LibraryAlbums.Input) async throws -> Operations.GetV1LibraryAlbums.Output
    func getV1LibraryArtists(_ input: Operations.GetV1LibraryArtists.Input) async throws -> Operations.GetV1LibraryArtists.Output
    func getV1PlaybackLyrics(_ input: Operations.GetV1PlaybackLyrics.Input) async throws -> Operations.GetV1PlaybackLyrics.Output
    func getV1PlaybackQueueState(_ input: Operations.GetV1PlaybackQueueState.Input) async throws -> Operations.GetV1PlaybackQueueState.Output
    func putV1PlaybackQueueState(_ input: Operations.PutV1PlaybackQueueState.Input) async throws -> Operations.PutV1PlaybackQueueState.Output
    func deleteV1PlaybackQueueState(_ input: Operations.DeleteV1PlaybackQueueState.Input) async throws -> Operations.DeleteV1PlaybackQueueState.Output
    func putV1PlaybackQueueStatePosition(_ input: Operations.PutV1PlaybackQueueStatePosition.Input) async throws -> Operations.PutV1PlaybackQueueStatePosition.Output
    func getV1Playlists(_ input: Operations.GetV1Playlists.Input) async throws -> Operations.GetV1Playlists.Output
    func postV1Playlists(_ input: Operations.PostV1Playlists.Input) async throws -> Operations.PostV1Playlists.Output
    func getV1PlaylistsPlaylistId(_ input: Operations.GetV1PlaylistsPlaylistId.Input) async throws -> Operations.GetV1PlaylistsPlaylistId.Output
    func patchV1PlaylistsPlaylistId(_ input: Operations.PatchV1PlaylistsPlaylistId.Input) async throws -> Operations.PatchV1PlaylistsPlaylistId.Output
    func deleteV1PlaylistsPlaylistId(_ input: Operations.DeleteV1PlaylistsPlaylistId.Input) async throws -> Operations.DeleteV1PlaylistsPlaylistId.Output
    func postV1PlaylistsPlaylistIdTracks(_ input: Operations.PostV1PlaylistsPlaylistIdTracks.Input) async throws -> Operations.PostV1PlaylistsPlaylistIdTracks.Output
    func deleteV1PlaylistsPlaylistIdTracks(_ input: Operations.DeleteV1PlaylistsPlaylistIdTracks.Input) async throws -> Operations.DeleteV1PlaylistsPlaylistIdTracks.Output
    func postV1PlaylistsPlaylistIdTracksBatch(_ input: Operations.PostV1PlaylistsPlaylistIdTracksBatch.Input) async throws -> Operations.PostV1PlaylistsPlaylistIdTracksBatch.Output
    func patchV1PlaylistsPlaylistIdTracksReorder(_ input: Operations.PatchV1PlaylistsPlaylistIdTracksReorder.Input) async throws -> Operations.PatchV1PlaylistsPlaylistIdTracksReorder.Output
    func postV1PublicAuthFailures(_ input: Operations.PostV1PublicAuthFailures.Input) async throws -> Operations.PostV1PublicAuthFailures.Output
    func getV1Search(_ input: Operations.GetV1Search.Input) async throws -> Operations.GetV1Search.Output
    func getV1SearchAlbumsAlbum(_ input: Operations.GetV1SearchAlbumsAlbum.Input) async throws -> Operations.GetV1SearchAlbumsAlbum.Output
    func getV1SearchArtistsChannel(_ input: Operations.GetV1SearchArtistsChannel.Input) async throws -> Operations.GetV1SearchArtistsChannel.Output
    func getV1SearchArtistsChannelUnreleased(_ input: Operations.GetV1SearchArtistsChannelUnreleased.Input) async throws -> Operations.GetV1SearchArtistsChannelUnreleased.Output
    func postV1SearchEvents(_ input: Operations.PostV1SearchEvents.Input) async throws -> Operations.PostV1SearchEvents.Output
    func getV1SearchFavorites(_ input: Operations.GetV1SearchFavorites.Input) async throws -> Operations.GetV1SearchFavorites.Output
    func putV1SearchFavorites(_ input: Operations.PutV1SearchFavorites.Input) async throws -> Operations.PutV1SearchFavorites.Output
    func deleteV1SearchFavorites(_ input: Operations.DeleteV1SearchFavorites.Input) async throws -> Operations.DeleteV1SearchFavorites.Output
    func getV1SearchHistory(_ input: Operations.GetV1SearchHistory.Input) async throws -> Operations.GetV1SearchHistory.Output
    func postV1SearchHistory(_ input: Operations.PostV1SearchHistory.Input) async throws -> Operations.PostV1SearchHistory.Output
    func deleteV1SearchHistory(_ input: Operations.DeleteV1SearchHistory.Input) async throws -> Operations.DeleteV1SearchHistory.Output
    func getV1SearchUnreleased(_ input: Operations.GetV1SearchUnreleased.Input) async throws -> Operations.GetV1SearchUnreleased.Output
    func postV1TelemetryEvents(_ input: Operations.PostV1TelemetryEvents.Input) async throws -> Operations.PostV1TelemetryEvents.Output
    func getV1Tracks(_ input: Operations.GetV1Tracks.Input) async throws -> Operations.GetV1Tracks.Output
    func postV1Tracks(_ input: Operations.PostV1Tracks.Input) async throws -> Operations.PostV1Tracks.Output
    func postV1TracksFeaturedBackfill(_ input: Operations.PostV1TracksFeaturedBackfill.Input) async throws -> Operations.PostV1TracksFeaturedBackfill.Output
    func getV1TracksFeaturing(_ input: Operations.GetV1TracksFeaturing.Input) async throws -> Operations.GetV1TracksFeaturing.Output
    func deleteV1TracksTrackId(_ input: Operations.DeleteV1TracksTrackId.Input) async throws -> Operations.DeleteV1TracksTrackId.Output
    func getV1TracksTrackIdAudio(_ input: Operations.GetV1TracksTrackIdAudio.Input) async throws -> Operations.GetV1TracksTrackIdAudio.Output
    func postV1TracksTrackIdAudioRecover(_ input: Operations.PostV1TracksTrackIdAudioRecover.Input) async throws -> Operations.PostV1TracksTrackIdAudioRecover.Output
    func postV1TracksTrackIdReacquire(_ input: Operations.PostV1TracksTrackIdReacquire.Input) async throws -> Operations.PostV1TracksTrackIdReacquire.Output
    func postV1TracksTrackIdRetry(_ input: Operations.PostV1TracksTrackIdRetry.Input) async throws -> Operations.PostV1TracksTrackIdRetry.Output
    func getV1TracksTrackIdStatus(_ input: Operations.GetV1TracksTrackIdStatus.Input) async throws -> Operations.GetV1TracksTrackIdStatus.Output
    func patchV1TracksTrackIdTrackNumber(_ input: Operations.PatchV1TracksTrackIdTrackNumber.Input) async throws -> Operations.PatchV1TracksTrackIdTrackNumber.Output
}

extension APIProtocol {
    public func postAuthV1Logout(
        query: Operations.PostAuthV1Logout.Input.Query = .init(),
        headers: Operations.PostAuthV1Logout.Input.Headers = .init()
    ) async throws -> Operations.PostAuthV1Logout.Output {
        try await postAuthV1Logout(Operations.PostAuthV1Logout.Input(
            query: query,
            headers: headers
        ))
    }
    public func postAuthV1Recover(
        query: Operations.PostAuthV1Recover.Input.Query = .init(),
        headers: Operations.PostAuthV1Recover.Input.Headers = .init(),
        body: Operations.PostAuthV1Recover.Input.Body
    ) async throws -> Operations.PostAuthV1Recover.Output {
        try await postAuthV1Recover(Operations.PostAuthV1Recover.Input(
            query: query,
            headers: headers,
            body: body
        ))
    }
    public func postAuthV1Signup(
        query: Operations.PostAuthV1Signup.Input.Query = .init(),
        headers: Operations.PostAuthV1Signup.Input.Headers = .init(),
        body: Operations.PostAuthV1Signup.Input.Body
    ) async throws -> Operations.PostAuthV1Signup.Output {
        try await postAuthV1Signup(Operations.PostAuthV1Signup.Input(
            query: query,
            headers: headers,
            body: body
        ))
    }
    public func postAuthV1Token(
        query: Operations.PostAuthV1Token.Input.Query,
        headers: Operations.PostAuthV1Token.Input.Headers = .init(),
        body: Operations.PostAuthV1Token.Input.Body
    ) async throws -> Operations.PostAuthV1Token.Output {
        try await postAuthV1Token(Operations.PostAuthV1Token.Input(
            query: query,
            headers: headers,
            body: body
        ))
    }
    public func getAuthV1User(headers: Operations.GetAuthV1User.Input.Headers = .init()) async throws -> Operations.GetAuthV1User.Output {
        try await getAuthV1User(Operations.GetAuthV1User.Input(headers: headers))
    }
    public func putAuthV1User(
        headers: Operations.PutAuthV1User.Input.Headers = .init(),
        body: Operations.PutAuthV1User.Input.Body
    ) async throws -> Operations.PutAuthV1User.Output {
        try await putAuthV1User(Operations.PutAuthV1User.Input(
            headers: headers,
            body: body
        ))
    }
    public func getAuthV1Verify(
        query: Operations.GetAuthV1Verify.Input.Query,
        headers: Operations.GetAuthV1Verify.Input.Headers = .init()
    ) async throws -> Operations.GetAuthV1Verify.Output {
        try await getAuthV1Verify(Operations.GetAuthV1Verify.Input(
            query: query,
            headers: headers
        ))
    }
    public func postAuthV1Verify(
        headers: Operations.PostAuthV1Verify.Input.Headers = .init(),
        body: Operations.PostAuthV1Verify.Input.Body
    ) async throws -> Operations.PostAuthV1Verify.Output {
        try await postAuthV1Verify(Operations.PostAuthV1Verify.Input(
            headers: headers,
            body: body
        ))
    }
    public func postV1AudioUrls(
        headers: Operations.PostV1AudioUrls.Input.Headers = .init(),
        body: Operations.PostV1AudioUrls.Input.Body
    ) async throws -> Operations.PostV1AudioUrls.Output {
        try await postV1AudioUrls(Operations.PostV1AudioUrls.Input(
            headers: headers,
            body: body
        ))
    }
    public func getV1DiscoveryAlbumsProviderExternalIdTracks(
        path: Operations.GetV1DiscoveryAlbumsProviderExternalIdTracks.Input.Path,
        query: Operations.GetV1DiscoveryAlbumsProviderExternalIdTracks.Input.Query = .init(),
        headers: Operations.GetV1DiscoveryAlbumsProviderExternalIdTracks.Input.Headers = .init()
    ) async throws -> Operations.GetV1DiscoveryAlbumsProviderExternalIdTracks.Output {
        try await getV1DiscoveryAlbumsProviderExternalIdTracks(Operations.GetV1DiscoveryAlbumsProviderExternalIdTracks.Input(
            path: path,
            query: query,
            headers: headers
        ))
    }
    public func getV1DiscoveryArtistsProviderExternalIdContent(
        path: Operations.GetV1DiscoveryArtistsProviderExternalIdContent.Input.Path,
        query: Operations.GetV1DiscoveryArtistsProviderExternalIdContent.Input.Query = .init(),
        headers: Operations.GetV1DiscoveryArtistsProviderExternalIdContent.Input.Headers = .init()
    ) async throws -> Operations.GetV1DiscoveryArtistsProviderExternalIdContent.Output {
        try await getV1DiscoveryArtistsProviderExternalIdContent(Operations.GetV1DiscoveryArtistsProviderExternalIdContent.Input(
            path: path,
            query: query,
            headers: headers
        ))
    }
    public func getV1DiscoveryArtistsProviderExternalIdUnreleased(
        path: Operations.GetV1DiscoveryArtistsProviderExternalIdUnreleased.Input.Path,
        query: Operations.GetV1DiscoveryArtistsProviderExternalIdUnreleased.Input.Query = .init(),
        headers: Operations.GetV1DiscoveryArtistsProviderExternalIdUnreleased.Input.Headers = .init()
    ) async throws -> Operations.GetV1DiscoveryArtistsProviderExternalIdUnreleased.Output {
        try await getV1DiscoveryArtistsProviderExternalIdUnreleased(Operations.GetV1DiscoveryArtistsProviderExternalIdUnreleased.Input(
            path: path,
            query: query,
            headers: headers
        ))
    }
    public func getV1DiscoveryEnrichment(
        query: Operations.GetV1DiscoveryEnrichment.Input.Query,
        headers: Operations.GetV1DiscoveryEnrichment.Input.Headers = .init()
    ) async throws -> Operations.GetV1DiscoveryEnrichment.Output {
        try await getV1DiscoveryEnrichment(Operations.GetV1DiscoveryEnrichment.Input(
            query: query,
            headers: headers
        ))
    }
    public func getV1DiscoveryEnrichmentDeezer(
        query: Operations.GetV1DiscoveryEnrichmentDeezer.Input.Query,
        headers: Operations.GetV1DiscoveryEnrichmentDeezer.Input.Headers = .init()
    ) async throws -> Operations.GetV1DiscoveryEnrichmentDeezer.Output {
        try await getV1DiscoveryEnrichmentDeezer(Operations.GetV1DiscoveryEnrichmentDeezer.Input(
            query: query,
            headers: headers
        ))
    }
    public func postV1DiscoveryEvents(
        headers: Operations.PostV1DiscoveryEvents.Input.Headers = .init(),
        body: Operations.PostV1DiscoveryEvents.Input.Body
    ) async throws -> Operations.PostV1DiscoveryEvents.Output {
        try await postV1DiscoveryEvents(Operations.PostV1DiscoveryEvents.Input(
            headers: headers,
            body: body
        ))
    }
    public func getV1DiscoveryFavorites(headers: Operations.GetV1DiscoveryFavorites.Input.Headers = .init()) async throws -> Operations.GetV1DiscoveryFavorites.Output {
        try await getV1DiscoveryFavorites(Operations.GetV1DiscoveryFavorites.Input(headers: headers))
    }
    public func putV1DiscoveryFavorites(
        headers: Operations.PutV1DiscoveryFavorites.Input.Headers = .init(),
        body: Operations.PutV1DiscoveryFavorites.Input.Body
    ) async throws -> Operations.PutV1DiscoveryFavorites.Output {
        try await putV1DiscoveryFavorites(Operations.PutV1DiscoveryFavorites.Input(
            headers: headers,
            body: body
        ))
    }
    public func deleteV1DiscoveryFavorites(
        headers: Operations.DeleteV1DiscoveryFavorites.Input.Headers = .init(),
        body: Operations.DeleteV1DiscoveryFavorites.Input.Body
    ) async throws -> Operations.DeleteV1DiscoveryFavorites.Output {
        try await deleteV1DiscoveryFavorites(Operations.DeleteV1DiscoveryFavorites.Input(
            headers: headers,
            body: body
        ))
    }
    public func getV1DiscoveryLyrics(
        query: Operations.GetV1DiscoveryLyrics.Input.Query,
        headers: Operations.GetV1DiscoveryLyrics.Input.Headers = .init()
    ) async throws -> Operations.GetV1DiscoveryLyrics.Output {
        try await getV1DiscoveryLyrics(Operations.GetV1DiscoveryLyrics.Input(
            query: query,
            headers: headers
        ))
    }
    public func getV1DiscoverySearch(
        query: Operations.GetV1DiscoverySearch.Input.Query,
        headers: Operations.GetV1DiscoverySearch.Input.Headers = .init()
    ) async throws -> Operations.GetV1DiscoverySearch.Output {
        try await getV1DiscoverySearch(Operations.GetV1DiscoverySearch.Input(
            query: query,
            headers: headers
        ))
    }
    public func getV1DiscoverySearchHistory(
        query: Operations.GetV1DiscoverySearchHistory.Input.Query = .init(),
        headers: Operations.GetV1DiscoverySearchHistory.Input.Headers = .init()
    ) async throws -> Operations.GetV1DiscoverySearchHistory.Output {
        try await getV1DiscoverySearchHistory(Operations.GetV1DiscoverySearchHistory.Input(
            query: query,
            headers: headers
        ))
    }
    public func postV1DiscoverySearchHistory(
        headers: Operations.PostV1DiscoverySearchHistory.Input.Headers = .init(),
        body: Operations.PostV1DiscoverySearchHistory.Input.Body
    ) async throws -> Operations.PostV1DiscoverySearchHistory.Output {
        try await postV1DiscoverySearchHistory(Operations.PostV1DiscoverySearchHistory.Input(
            headers: headers,
            body: body
        ))
    }
    public func deleteV1DiscoverySearchHistory(headers: Operations.DeleteV1DiscoverySearchHistory.Input.Headers = .init()) async throws -> Operations.DeleteV1DiscoverySearchHistory.Output {
        try await deleteV1DiscoverySearchHistory(Operations.DeleteV1DiscoverySearchHistory.Input(headers: headers))
    }
    public func getV1DiscoverySuggest(
        query: Operations.GetV1DiscoverySuggest.Input.Query,
        headers: Operations.GetV1DiscoverySuggest.Input.Headers = .init()
    ) async throws -> Operations.GetV1DiscoverySuggest.Output {
        try await getV1DiscoverySuggest(Operations.GetV1DiscoverySuggest.Input(
            query: query,
            headers: headers
        ))
    }
    public func getV1DiscoveryTracksProviderExternalIdRelated(
        path: Operations.GetV1DiscoveryTracksProviderExternalIdRelated.Input.Path,
        query: Operations.GetV1DiscoveryTracksProviderExternalIdRelated.Input.Query = .init(),
        headers: Operations.GetV1DiscoveryTracksProviderExternalIdRelated.Input.Headers = .init()
    ) async throws -> Operations.GetV1DiscoveryTracksProviderExternalIdRelated.Output {
        try await getV1DiscoveryTracksProviderExternalIdRelated(Operations.GetV1DiscoveryTracksProviderExternalIdRelated.Input(
            path: path,
            query: query,
            headers: headers
        ))
    }
    public func getV1DiscoveryUnreleasedSearch(
        query: Operations.GetV1DiscoveryUnreleasedSearch.Input.Query = .init(),
        headers: Operations.GetV1DiscoveryUnreleasedSearch.Input.Headers = .init()
    ) async throws -> Operations.GetV1DiscoveryUnreleasedSearch.Output {
        try await getV1DiscoveryUnreleasedSearch(Operations.GetV1DiscoveryUnreleasedSearch.Input(
            query: query,
            headers: headers
        ))
    }
    public func getV1Downloads(headers: Operations.GetV1Downloads.Input.Headers = .init()) async throws -> Operations.GetV1Downloads.Output {
        try await getV1Downloads(Operations.GetV1Downloads.Input(headers: headers))
    }
    public func getV1Events(headers: Operations.GetV1Events.Input.Headers = .init()) async throws -> Operations.GetV1Events.Output {
        try await getV1Events(Operations.GetV1Events.Input(headers: headers))
    }
    public func getV1LibraryAlbums(
        query: Operations.GetV1LibraryAlbums.Input.Query = .init(),
        headers: Operations.GetV1LibraryAlbums.Input.Headers = .init()
    ) async throws -> Operations.GetV1LibraryAlbums.Output {
        try await getV1LibraryAlbums(Operations.GetV1LibraryAlbums.Input(
            query: query,
            headers: headers
        ))
    }
    public func getV1LibraryArtists(
        query: Operations.GetV1LibraryArtists.Input.Query = .init(),
        headers: Operations.GetV1LibraryArtists.Input.Headers = .init()
    ) async throws -> Operations.GetV1LibraryArtists.Output {
        try await getV1LibraryArtists(Operations.GetV1LibraryArtists.Input(
            query: query,
            headers: headers
        ))
    }
    public func getV1PlaybackLyrics(
        query: Operations.GetV1PlaybackLyrics.Input.Query,
        headers: Operations.GetV1PlaybackLyrics.Input.Headers = .init()
    ) async throws -> Operations.GetV1PlaybackLyrics.Output {
        try await getV1PlaybackLyrics(Operations.GetV1PlaybackLyrics.Input(
            query: query,
            headers: headers
        ))
    }
    public func getV1PlaybackQueueState(headers: Operations.GetV1PlaybackQueueState.Input.Headers = .init()) async throws -> Operations.GetV1PlaybackQueueState.Output {
        try await getV1PlaybackQueueState(Operations.GetV1PlaybackQueueState.Input(headers: headers))
    }
    public func putV1PlaybackQueueState(
        headers: Operations.PutV1PlaybackQueueState.Input.Headers = .init(),
        body: Operations.PutV1PlaybackQueueState.Input.Body
    ) async throws -> Operations.PutV1PlaybackQueueState.Output {
        try await putV1PlaybackQueueState(Operations.PutV1PlaybackQueueState.Input(
            headers: headers,
            body: body
        ))
    }
    public func deleteV1PlaybackQueueState(headers: Operations.DeleteV1PlaybackQueueState.Input.Headers = .init()) async throws -> Operations.DeleteV1PlaybackQueueState.Output {
        try await deleteV1PlaybackQueueState(Operations.DeleteV1PlaybackQueueState.Input(headers: headers))
    }
    public func putV1PlaybackQueueStatePosition(
        headers: Operations.PutV1PlaybackQueueStatePosition.Input.Headers = .init(),
        body: Operations.PutV1PlaybackQueueStatePosition.Input.Body
    ) async throws -> Operations.PutV1PlaybackQueueStatePosition.Output {
        try await putV1PlaybackQueueStatePosition(Operations.PutV1PlaybackQueueStatePosition.Input(
            headers: headers,
            body: body
        ))
    }
    public func getV1Playlists(
        query: Operations.GetV1Playlists.Input.Query = .init(),
        headers: Operations.GetV1Playlists.Input.Headers = .init()
    ) async throws -> Operations.GetV1Playlists.Output {
        try await getV1Playlists(Operations.GetV1Playlists.Input(
            query: query,
            headers: headers
        ))
    }
    public func postV1Playlists(
        headers: Operations.PostV1Playlists.Input.Headers = .init(),
        body: Operations.PostV1Playlists.Input.Body
    ) async throws -> Operations.PostV1Playlists.Output {
        try await postV1Playlists(Operations.PostV1Playlists.Input(
            headers: headers,
            body: body
        ))
    }
    public func getV1PlaylistsPlaylistId(
        path: Operations.GetV1PlaylistsPlaylistId.Input.Path,
        headers: Operations.GetV1PlaylistsPlaylistId.Input.Headers = .init()
    ) async throws -> Operations.GetV1PlaylistsPlaylistId.Output {
        try await getV1PlaylistsPlaylistId(Operations.GetV1PlaylistsPlaylistId.Input(
            path: path,
            headers: headers
        ))
    }
    public func patchV1PlaylistsPlaylistId(
        path: Operations.PatchV1PlaylistsPlaylistId.Input.Path,
        headers: Operations.PatchV1PlaylistsPlaylistId.Input.Headers = .init(),
        body: Operations.PatchV1PlaylistsPlaylistId.Input.Body
    ) async throws -> Operations.PatchV1PlaylistsPlaylistId.Output {
        try await patchV1PlaylistsPlaylistId(Operations.PatchV1PlaylistsPlaylistId.Input(
            path: path,
            headers: headers,
            body: body
        ))
    }
    public func deleteV1PlaylistsPlaylistId(
        path: Operations.DeleteV1PlaylistsPlaylistId.Input.Path,
        headers: Operations.DeleteV1PlaylistsPlaylistId.Input.Headers = .init()
    ) async throws -> Operations.DeleteV1PlaylistsPlaylistId.Output {
        try await deleteV1PlaylistsPlaylistId(Operations.DeleteV1PlaylistsPlaylistId.Input(
            path: path,
            headers: headers
        ))
    }
    public func postV1PlaylistsPlaylistIdTracks(
        path: Operations.PostV1PlaylistsPlaylistIdTracks.Input.Path,
        headers: Operations.PostV1PlaylistsPlaylistIdTracks.Input.Headers = .init(),
        body: Operations.PostV1PlaylistsPlaylistIdTracks.Input.Body
    ) async throws -> Operations.PostV1PlaylistsPlaylistIdTracks.Output {
        try await postV1PlaylistsPlaylistIdTracks(Operations.PostV1PlaylistsPlaylistIdTracks.Input(
            path: path,
            headers: headers,
            body: body
        ))
    }
    public func deleteV1PlaylistsPlaylistIdTracks(
        path: Operations.DeleteV1PlaylistsPlaylistIdTracks.Input.Path,
        headers: Operations.DeleteV1PlaylistsPlaylistIdTracks.Input.Headers = .init(),
        body: Operations.DeleteV1PlaylistsPlaylistIdTracks.Input.Body
    ) async throws -> Operations.DeleteV1PlaylistsPlaylistIdTracks.Output {
        try await deleteV1PlaylistsPlaylistIdTracks(Operations.DeleteV1PlaylistsPlaylistIdTracks.Input(
            path: path,
            headers: headers,
            body: body
        ))
    }
    public func postV1PlaylistsPlaylistIdTracksBatch(
        path: Operations.PostV1PlaylistsPlaylistIdTracksBatch.Input.Path,
        headers: Operations.PostV1PlaylistsPlaylistIdTracksBatch.Input.Headers = .init(),
        body: Operations.PostV1PlaylistsPlaylistIdTracksBatch.Input.Body
    ) async throws -> Operations.PostV1PlaylistsPlaylistIdTracksBatch.Output {
        try await postV1PlaylistsPlaylistIdTracksBatch(Operations.PostV1PlaylistsPlaylistIdTracksBatch.Input(
            path: path,
            headers: headers,
            body: body
        ))
    }
    public func patchV1PlaylistsPlaylistIdTracksReorder(
        path: Operations.PatchV1PlaylistsPlaylistIdTracksReorder.Input.Path,
        headers: Operations.PatchV1PlaylistsPlaylistIdTracksReorder.Input.Headers = .init(),
        body: Operations.PatchV1PlaylistsPlaylistIdTracksReorder.Input.Body
    ) async throws -> Operations.PatchV1PlaylistsPlaylistIdTracksReorder.Output {
        try await patchV1PlaylistsPlaylistIdTracksReorder(Operations.PatchV1PlaylistsPlaylistIdTracksReorder.Input(
            path: path,
            headers: headers,
            body: body
        ))
    }
    public func postV1PublicAuthFailures(
        headers: Operations.PostV1PublicAuthFailures.Input.Headers = .init(),
        body: Operations.PostV1PublicAuthFailures.Input.Body
    ) async throws -> Operations.PostV1PublicAuthFailures.Output {
        try await postV1PublicAuthFailures(Operations.PostV1PublicAuthFailures.Input(
            headers: headers,
            body: body
        ))
    }
    public func getV1Search(
        query: Operations.GetV1Search.Input.Query,
        headers: Operations.GetV1Search.Input.Headers = .init()
    ) async throws -> Operations.GetV1Search.Output {
        try await getV1Search(Operations.GetV1Search.Input(
            query: query,
            headers: headers
        ))
    }
    public func getV1SearchAlbumsAlbum(
        path: Operations.GetV1SearchAlbumsAlbum.Input.Path,
        headers: Operations.GetV1SearchAlbumsAlbum.Input.Headers = .init()
    ) async throws -> Operations.GetV1SearchAlbumsAlbum.Output {
        try await getV1SearchAlbumsAlbum(Operations.GetV1SearchAlbumsAlbum.Input(
            path: path,
            headers: headers
        ))
    }
    public func getV1SearchArtistsChannel(
        path: Operations.GetV1SearchArtistsChannel.Input.Path,
        headers: Operations.GetV1SearchArtistsChannel.Input.Headers = .init()
    ) async throws -> Operations.GetV1SearchArtistsChannel.Output {
        try await getV1SearchArtistsChannel(Operations.GetV1SearchArtistsChannel.Input(
            path: path,
            headers: headers
        ))
    }
    public func getV1SearchArtistsChannelUnreleased(
        path: Operations.GetV1SearchArtistsChannelUnreleased.Input.Path,
        query: Operations.GetV1SearchArtistsChannelUnreleased.Input.Query = .init(),
        headers: Operations.GetV1SearchArtistsChannelUnreleased.Input.Headers = .init()
    ) async throws -> Operations.GetV1SearchArtistsChannelUnreleased.Output {
        try await getV1SearchArtistsChannelUnreleased(Operations.GetV1SearchArtistsChannelUnreleased.Input(
            path: path,
            query: query,
            headers: headers
        ))
    }
    public func postV1SearchEvents(
        headers: Operations.PostV1SearchEvents.Input.Headers = .init(),
        body: Operations.PostV1SearchEvents.Input.Body
    ) async throws -> Operations.PostV1SearchEvents.Output {
        try await postV1SearchEvents(Operations.PostV1SearchEvents.Input(
            headers: headers,
            body: body
        ))
    }
    public func getV1SearchFavorites(headers: Operations.GetV1SearchFavorites.Input.Headers = .init()) async throws -> Operations.GetV1SearchFavorites.Output {
        try await getV1SearchFavorites(Operations.GetV1SearchFavorites.Input(headers: headers))
    }
    public func putV1SearchFavorites(
        headers: Operations.PutV1SearchFavorites.Input.Headers = .init(),
        body: Operations.PutV1SearchFavorites.Input.Body
    ) async throws -> Operations.PutV1SearchFavorites.Output {
        try await putV1SearchFavorites(Operations.PutV1SearchFavorites.Input(
            headers: headers,
            body: body
        ))
    }
    public func deleteV1SearchFavorites(
        headers: Operations.DeleteV1SearchFavorites.Input.Headers = .init(),
        body: Operations.DeleteV1SearchFavorites.Input.Body
    ) async throws -> Operations.DeleteV1SearchFavorites.Output {
        try await deleteV1SearchFavorites(Operations.DeleteV1SearchFavorites.Input(
            headers: headers,
            body: body
        ))
    }
    public func getV1SearchHistory(
        query: Operations.GetV1SearchHistory.Input.Query = .init(),
        headers: Operations.GetV1SearchHistory.Input.Headers = .init()
    ) async throws -> Operations.GetV1SearchHistory.Output {
        try await getV1SearchHistory(Operations.GetV1SearchHistory.Input(
            query: query,
            headers: headers
        ))
    }
    public func postV1SearchHistory(
        headers: Operations.PostV1SearchHistory.Input.Headers = .init(),
        body: Operations.PostV1SearchHistory.Input.Body
    ) async throws -> Operations.PostV1SearchHistory.Output {
        try await postV1SearchHistory(Operations.PostV1SearchHistory.Input(
            headers: headers,
            body: body
        ))
    }
    public func deleteV1SearchHistory(headers: Operations.DeleteV1SearchHistory.Input.Headers = .init()) async throws -> Operations.DeleteV1SearchHistory.Output {
        try await deleteV1SearchHistory(Operations.DeleteV1SearchHistory.Input(headers: headers))
    }
    public func getV1SearchUnreleased(
        query: Operations.GetV1SearchUnreleased.Input.Query = .init(),
        headers: Operations.GetV1SearchUnreleased.Input.Headers = .init()
    ) async throws -> Operations.GetV1SearchUnreleased.Output {
        try await getV1SearchUnreleased(Operations.GetV1SearchUnreleased.Input(
            query: query,
            headers: headers
        ))
    }
    public func postV1TelemetryEvents(
        headers: Operations.PostV1TelemetryEvents.Input.Headers = .init(),
        body: Operations.PostV1TelemetryEvents.Input.Body
    ) async throws -> Operations.PostV1TelemetryEvents.Output {
        try await postV1TelemetryEvents(Operations.PostV1TelemetryEvents.Input(
            headers: headers,
            body: body
        ))
    }
    public func getV1Tracks(
        query: Operations.GetV1Tracks.Input.Query = .init(),
        headers: Operations.GetV1Tracks.Input.Headers = .init()
    ) async throws -> Operations.GetV1Tracks.Output {
        try await getV1Tracks(Operations.GetV1Tracks.Input(
            query: query,
            headers: headers
        ))
    }
    public func postV1Tracks(
        headers: Operations.PostV1Tracks.Input.Headers = .init(),
        body: Operations.PostV1Tracks.Input.Body
    ) async throws -> Operations.PostV1Tracks.Output {
        try await postV1Tracks(Operations.PostV1Tracks.Input(
            headers: headers,
            body: body
        ))
    }
    public func postV1TracksFeaturedBackfill(
        query: Operations.PostV1TracksFeaturedBackfill.Input.Query = .init(),
        headers: Operations.PostV1TracksFeaturedBackfill.Input.Headers = .init()
    ) async throws -> Operations.PostV1TracksFeaturedBackfill.Output {
        try await postV1TracksFeaturedBackfill(Operations.PostV1TracksFeaturedBackfill.Input(
            query: query,
            headers: headers
        ))
    }
    public func getV1TracksFeaturing(
        query: Operations.GetV1TracksFeaturing.Input.Query = .init(),
        headers: Operations.GetV1TracksFeaturing.Input.Headers = .init()
    ) async throws -> Operations.GetV1TracksFeaturing.Output {
        try await getV1TracksFeaturing(Operations.GetV1TracksFeaturing.Input(
            query: query,
            headers: headers
        ))
    }
    public func deleteV1TracksTrackId(
        path: Operations.DeleteV1TracksTrackId.Input.Path,
        headers: Operations.DeleteV1TracksTrackId.Input.Headers = .init()
    ) async throws -> Operations.DeleteV1TracksTrackId.Output {
        try await deleteV1TracksTrackId(Operations.DeleteV1TracksTrackId.Input(
            path: path,
            headers: headers
        ))
    }
    public func getV1TracksTrackIdAudio(
        path: Operations.GetV1TracksTrackIdAudio.Input.Path,
        headers: Operations.GetV1TracksTrackIdAudio.Input.Headers = .init()
    ) async throws -> Operations.GetV1TracksTrackIdAudio.Output {
        try await getV1TracksTrackIdAudio(Operations.GetV1TracksTrackIdAudio.Input(
            path: path,
            headers: headers
        ))
    }
    public func postV1TracksTrackIdAudioRecover(
        path: Operations.PostV1TracksTrackIdAudioRecover.Input.Path,
        headers: Operations.PostV1TracksTrackIdAudioRecover.Input.Headers = .init()
    ) async throws -> Operations.PostV1TracksTrackIdAudioRecover.Output {
        try await postV1TracksTrackIdAudioRecover(Operations.PostV1TracksTrackIdAudioRecover.Input(
            path: path,
            headers: headers
        ))
    }
    public func postV1TracksTrackIdReacquire(
        path: Operations.PostV1TracksTrackIdReacquire.Input.Path,
        headers: Operations.PostV1TracksTrackIdReacquire.Input.Headers = .init()
    ) async throws -> Operations.PostV1TracksTrackIdReacquire.Output {
        try await postV1TracksTrackIdReacquire(Operations.PostV1TracksTrackIdReacquire.Input(
            path: path,
            headers: headers
        ))
    }
    public func postV1TracksTrackIdRetry(
        path: Operations.PostV1TracksTrackIdRetry.Input.Path,
        headers: Operations.PostV1TracksTrackIdRetry.Input.Headers = .init()
    ) async throws -> Operations.PostV1TracksTrackIdRetry.Output {
        try await postV1TracksTrackIdRetry(Operations.PostV1TracksTrackIdRetry.Input(
            path: path,
            headers: headers
        ))
    }
    public func getV1TracksTrackIdStatus(
        path: Operations.GetV1TracksTrackIdStatus.Input.Path,
        headers: Operations.GetV1TracksTrackIdStatus.Input.Headers = .init()
    ) async throws -> Operations.GetV1TracksTrackIdStatus.Output {
        try await getV1TracksTrackIdStatus(Operations.GetV1TracksTrackIdStatus.Input(
            path: path,
            headers: headers
        ))
    }
    public func patchV1TracksTrackIdTrackNumber(
        path: Operations.PatchV1TracksTrackIdTrackNumber.Input.Path,
        headers: Operations.PatchV1TracksTrackIdTrackNumber.Input.Headers = .init(),
        body: Operations.PatchV1TracksTrackIdTrackNumber.Input.Body
    ) async throws -> Operations.PatchV1TracksTrackIdTrackNumber.Output {
        try await patchV1TracksTrackIdTrackNumber(Operations.PatchV1TracksTrackIdTrackNumber.Input(
            path: path,
            headers: headers,
            body: body
        ))
    }
}

public enum Servers {}
