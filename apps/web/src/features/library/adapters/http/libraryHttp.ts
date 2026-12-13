import {
  parseAddOutcome,
  parseAlbumPage,
  parseArtistPage,
  parseFeaturing,
  parsePlaylist,
  parsePlaylistDetail,
  parsePlaylistPage,
  parseRemoved,
  parseTrackFacts,
  parseTrackPage,
} from '@features/library/adapters/http/libraryDecode';
import type {
  LibraryPort,
  PageRequest,
  PlaylistsPort,
  TrackScope,
} from '@features/library/ports/libraryPorts';
import type { components } from '@generated/wire.generated';
import type { ApiClient, ApiQuery } from '@shared/apiClient';
import { route } from '@shared/apiClient';

type Schemas = components['schemas'];

function pageQuery(request: PageRequest): ApiQuery {
  return {
    q: request.q === '' ? undefined : request.q,
    sort: request.sort ?? undefined,
    limit: request.limit,
    offset: request.offset > 0 ? request.offset : undefined,
  };
}

function scopeQuery(scope: TrackScope): ApiQuery {
  switch (scope.by) {
    case 'all':
      return {};
    case 'album':
      return { album_key: scope.identityKey };
    case 'artist':
      return { artist_key: scope.identityKey };
  }
}

export function createHttpLibraryPort(client: ApiClient): LibraryPort {
  return {
    tracks: async (request, signal) =>
      parseTrackPage(
        await client.get(
          route('/v1/tracks'),
          { ...pageQuery(request), ...scopeQuery(request.scope) },
          signal,
        ),
      ),
    albums: async (request, signal) =>
      parseAlbumPage(
        await client.get(
          route('/v1/library/albums'),
          { ...pageQuery(request), artist_key: request.artistKey },
          signal,
        ),
      ),
    artists: async (request, signal) =>
      parseArtistPage(await client.get(route('/v1/library/artists'), pageQuery(request), signal)),
    featuring: async (artist, signal) =>
      parseFeaturing(
        await client.get(
          route('/v1/tracks/featuring'),
          {
            name: artist.name ?? undefined,
            mbid: artist.mbid ?? undefined,
            deezer_id: artist.deezerId ?? undefined,
          },
          signal,
        ),
      ),
    facts: async (trackId, signal) =>
      parseTrackFacts(
        await client.get(route('/v1/tracks/{trackId}/status', { trackId }), {}, signal),
      ),
    deleteTrack: async (trackId) => {
      await client.send('DELETE', route('/v1/tracks/{trackId}', { trackId }));
    },
    retryDownload: async (trackId) => {
      await client.send('POST', route('/v1/tracks/{trackId}/retry', { trackId }));
    },
    reacquire: async (trackId) => {
      await client.send('POST', route('/v1/tracks/{trackId}/reacquire', { trackId }));
    },
    setTrackNumber: async (trackId, trackNumber) => {
      const body: Schemas['SetTrackNumberRequest'] = { track_number: trackNumber };
      await client.send('PATCH', route('/v1/tracks/{trackId}/track-number', { trackId }), body);
    },
  };
}

export function createHttpPlaylistsPort(client: ApiClient): PlaylistsPort {
  return {
    list: async (request, signal) =>
      parsePlaylistPage(
        await client.get(
          route('/v1/playlists'),
          {
            q: request.q === '' ? undefined : request.q,
            sort: request.sort,
            limit: request.limit,
            offset: request.offset > 0 ? request.offset : undefined,
          },
          signal,
        ),
      ),
    detail: async (playlistId, signal) =>
      parsePlaylistDetail(
        await client.get(route('/v1/playlists/{playlistId}', { playlistId }), {}, signal),
      ),
    create: async (name, idempotencyKey) => {
      const body: Schemas['CreatePlaylistRequest'] = { name };
      return parsePlaylist(
        await client.send('POST', route('/v1/playlists'), body, {
          'Idempotency-Key': idempotencyKey,
        }),
      );
    },
    rename: async (playlistId, name) => {
      const body: Schemas['RenamePlaylistRequest'] = { name };
      return parsePlaylist(
        await client.send('PATCH', route('/v1/playlists/{playlistId}', { playlistId }), body),
      );
    },
    remove: async (playlistId) => {
      await client.send('DELETE', route('/v1/playlists/{playlistId}', { playlistId }));
    },
    addTracks: async (playlistId, trackIds) => {
      const body: Schemas['AddTracksToPlaylistRequest'] = { track_ids: trackIds };
      return parseAddOutcome(
        await client.send(
          'POST',
          route('/v1/playlists/{playlistId}/tracks/batch', { playlistId }),
          body,
        ),
      );
    },
    removeTracks: async (playlistId, trackIds) => {
      const body: Schemas['RemoveTracksFromPlaylistRequest'] = { track_ids: trackIds };
      return parseRemoved(
        await client.send(
          'DELETE',
          route('/v1/playlists/{playlistId}/tracks', { playlistId }),
          body,
        ),
      );
    },
    reorder: async (playlistId, trackIds) => {
      const body: Schemas['ReorderTracksRequest'] = { track_ids: trackIds };
      await client.send(
        'PATCH',
        route('/v1/playlists/{playlistId}/tracks/reorder', { playlistId }),
        body,
      );
    },
  };
}
