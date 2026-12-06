import { signalInit, withQuery, type ApiClient } from '@shared/apiClient/adapters/http';
import { clampLimit } from '@shared/apiClient/core/endpointLimits';
import type { components } from '@shared/apiClient/core/wire.generated';
import {
  asPlaylistId,
  idPathSegment,
  type AddTracksToPlaylistRequest,
  type AddTracksToPlaylistResponse,
  type CreatePlaylistRequest,
  type ListPlaylistsResponse,
  type PlaylistDetailResponse,
  type PlaylistId,
  type PlaylistResponse,
  type RemoveTracksFromPlaylistRequest,
  type RemoveTracksFromPlaylistResponse,
} from '@shared/catalog';
import { parseTrackResponse } from '@shared/apiClient/adapters/tracks';
import {
  asCount,
  asNumber,
  asRecord,
  asString,
  parseArray,
  parseListEnvelope,
} from '@shared/apiClient/core/wireDecoders';

type Schemas = components['schemas'];

function buildPlaylistResponse(r: Record<string, unknown>, at: string): PlaylistResponse {
  return {
    id: asPlaylistId(asString(r.id, `${at}.id`)),
    name: asString(r.name, `${at}.name`),
    track_count: asNumber(r.track_count, `${at}.track_count`),
    preview_artwork_urls: parseArray(
      r.preview_artwork_urls,
      `${at}.preview_artwork_urls`,
      asString,
    ),
    created_at: asString(r.created_at, `${at}.created_at`),
    updated_at: asString(r.updated_at, `${at}.updated_at`),
  } satisfies Schemas['PlaylistResponse'];
}

function parsePlaylistResponse(value: unknown, at = 'PlaylistResponse'): PlaylistResponse {
  return buildPlaylistResponse(asRecord(value, at), at);
}

function parseListPlaylistsResponse(
  value: unknown,
  at = 'ListPlaylistsResponse',
): ListPlaylistsResponse {
  const r = asRecord(value, at);
  return parseListEnvelope(r, at, parsePlaylistResponse);
}

function parsePlaylistDetailResponse(
  value: unknown,
  at = 'PlaylistDetailResponse',
): PlaylistDetailResponse {
  const r = asRecord(value, at);
  return {
    ...buildPlaylistResponse(r, at),
    total_duration_seconds: asNumber(r.total_duration_seconds, `${at}.total_duration_seconds`),
    tracks: parseArray(r.tracks, `${at}.tracks`, parseTrackResponse),
  } satisfies Schemas['PlaylistDetailResponse'];
}

function parseAddTracksToPlaylistResponse(
  value: unknown,
  at = 'AddTracksToPlaylistResponse',
): AddTracksToPlaylistResponse {
  const r = asRecord(value, at);
  return {
    added: asCount(r.added, `${at}.added`),
    skipped: asCount(r.skipped, `${at}.skipped`),
  } satisfies Schemas['AddTracksToPlaylistResponse'];
}

function parseRemoveTracksFromPlaylistResponse(
  value: unknown,
  at = 'RemoveTracksFromPlaylistResponse',
): RemoveTracksFromPlaylistResponse {
  const r = asRecord(value, at);
  return {
    removed: asCount(r.removed, `${at}.removed`),
  } satisfies Schemas['RemoveTracksFromPlaylistResponse'];
}

export interface PlaylistPage {
  limit?: number;
  offset?: number;
  sort?: 'recent' | 'az';
}

function playlistPageParams(page: PlaylistPage): URLSearchParams {
  const params = new URLSearchParams();
  if (page.limit !== undefined) params.set('limit', String(clampLimit('library_page', page.limit)));
  if (page.offset !== undefined) params.set('offset', String(page.offset));
  if (page.sort !== undefined) params.set('sort', page.sort);
  return params;
}

const IDEMPOTENCY_HEADER = 'Idempotency-Key';

export function createPlaylistsApi({ apiFetch, apiSend }: Pick<ApiClient, 'apiFetch' | 'apiSend'>) {
  async function getPlaylists(
    page: PlaylistPage = {},
    signal?: AbortSignal,
  ): Promise<ListPlaylistsResponse> {
    return parseListPlaylistsResponse(
      await apiFetch(withQuery('/v1/playlists', playlistPageParams(page)), signalInit(signal)),
    );
  }

  async function getPlaylist(
    id: PlaylistId,
    signal?: AbortSignal,
  ): Promise<PlaylistDetailResponse> {
    return parsePlaylistDetailResponse(
      await apiFetch(`/v1/playlists/${idPathSegment(id)}`, signalInit(signal)),
    );
  }

  async function createPlaylist(
    body: CreatePlaylistRequest,
    idempotencyKey: string,
  ): Promise<PlaylistResponse> {
    return parsePlaylistResponse(
      await apiSend('/v1/playlists', 'POST', body satisfies Schemas['CreatePlaylistRequest'], {
        headers: { [IDEMPOTENCY_HEADER]: idempotencyKey },
      }),
    );
  }

  async function renamePlaylist(id: PlaylistId, name: string): Promise<PlaylistResponse> {
    return parsePlaylistResponse(
      await apiSend(`/v1/playlists/${idPathSegment(id)}`, 'PATCH', {
        name,
      } satisfies Schemas['RenamePlaylistRequest']),
    );
  }

  async function deletePlaylist(id: PlaylistId): Promise<void> {
    await apiFetch(`/v1/playlists/${idPathSegment(id)}`, { method: 'DELETE' });
  }

  async function addTracksToPlaylist(
    playlistId: PlaylistId,
    body: AddTracksToPlaylistRequest,
  ): Promise<AddTracksToPlaylistResponse> {
    return parseAddTracksToPlaylistResponse(
      await apiSend(
        `/v1/playlists/${idPathSegment(playlistId)}/tracks/batch`,
        'POST',
        body satisfies Schemas['AddTracksToPlaylistRequest'],
      ),
    );
  }

  async function removeTracksFromPlaylist(
    playlistId: PlaylistId,
    body: RemoveTracksFromPlaylistRequest,
  ): Promise<RemoveTracksFromPlaylistResponse> {
    return parseRemoveTracksFromPlaylistResponse(
      await apiSend(
        `/v1/playlists/${idPathSegment(playlistId)}/tracks`,
        'DELETE',
        body satisfies Schemas['RemoveTracksFromPlaylistRequest'],
      ),
    );
  }

  return {
    getPlaylists,
    getPlaylist,
    createPlaylist,
    renamePlaylist,
    deletePlaylist,
    addTracksToPlaylist,
    removeTracksFromPlaylist,
  };
}
