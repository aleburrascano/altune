import type { ApiClient, ApiQuery } from '@shared/apiClient';
import type { components } from '@generated/wire.generated';
import {
  parseAddOutcome,
  parseAlbumPage,
  parseArtistPage,
  parseFeaturing,
  parsePlaylist,
  parsePlaylistDetail,
  parsePlaylistPage,
  parseTrackPage,
} from '@features/library/adapters/http/libraryDecode';
import type {
  LibraryPort,
  PageRequest,
  PlaylistsPort,
  TrackScope,
} from '@features/library/ports/libraryPorts';

type Schemas = components['schemas'];

const PLAYLISTS = '/v1/playlists';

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

function trackPath(trackId: string): string {
  return `/v1/tracks/${encodeURIComponent(trackId)}`;
}

export function createHttpLibraryPort(client: ApiClient): LibraryPort {
  return {
    tracks: async (request, signal) =>
      parseTrackPage(
        await client.get(
          '/v1/tracks',
          { ...pageQuery(request), ...scopeQuery(request.scope) },
          signal,
        ),
      ),
    albums: async (request, signal) =>
      parseAlbumPage(await client.get('/v1/library/albums', pageQuery(request), signal)),
    artists: async (request, signal) =>
      parseArtistPage(await client.get('/v1/library/artists', pageQuery(request), signal)),
    featuring: async (artist, signal) =>
      parseFeaturing(
        await client.get(
          '/v1/tracks/featuring',
          {
            name: artist.name ?? undefined,
            mbid: artist.mbid ?? undefined,
            deezer_id: artist.deezerId ?? undefined,
          },
          signal,
        ),
      ),
    deleteTrack: async (trackId) => {
      await client.send('DELETE', trackPath(trackId));
    },
    retryDownload: async (trackId) => {
      await client.send('POST', `${trackPath(trackId)}/retry`);
    },
  };
}

function playlistPath(playlistId: string): string {
  return `${PLAYLISTS}/${encodeURIComponent(playlistId)}`;
}

export function createHttpPlaylistsPort(client: ApiClient): PlaylistsPort {
  return {
    list: async (request, signal) =>
      parsePlaylistPage(
        await client.get(
          PLAYLISTS,
          {
            sort: request.sort,
            limit: request.limit,
            offset: request.offset > 0 ? request.offset : undefined,
          },
          signal,
        ),
      ),
    detail: async (playlistId, signal) =>
      parsePlaylistDetail(await client.get(playlistPath(playlistId), {}, signal)),
    create: async (name, idempotencyKey) => {
      const body: Schemas['CreatePlaylistRequest'] = { name };
      return parsePlaylist(
        await client.send('POST', PLAYLISTS, body, { 'Idempotency-Key': idempotencyKey }),
      );
    },
    rename: async (playlistId, name) => {
      const body: Schemas['RenamePlaylistRequest'] = { name };
      return parsePlaylist(await client.send('PATCH', playlistPath(playlistId), body));
    },
    remove: async (playlistId) => {
      await client.send('DELETE', playlistPath(playlistId));
    },
    addTracks: async (playlistId, trackIds) => {
      const body: Schemas['AddTracksToPlaylistRequest'] = { track_ids: trackIds };
      return parseAddOutcome(
        await client.send('POST', `${playlistPath(playlistId)}/tracks/batch`, body),
      );
    },
    removeTracks: async (playlistId, trackIds) => {
      const body: Schemas['RemoveTracksFromPlaylistRequest'] = { track_ids: trackIds };
      await client.send('DELETE', `${playlistPath(playlistId)}/tracks`, body);
    },
  };
}
