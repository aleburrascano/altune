import { QueryClient, type InfiniteData } from '@tanstack/react-query';
import { asPlaylistId, asTrackId } from '@shared/catalog';
import { partialOf } from '@testing/typedDoubles';
import {
  listTracksResponseFactory,
  playlistDetailResponseFactory,
  trackResponseFactory,
} from '@testing/factories';
import type { ListTracksResponse, TrackResponse, PlaylistDetailResponse } from '@shared/catalog';
import { libraryKeys } from '@shared/query';

export function makeTrack(overrides: Partial<TrackResponse> = {}): TrackResponse {
  const defaults = trackResponseFactory.build({
    id: asTrackId('t1'),
    title: 'Track One',
    artist: 'Artist One',
    album: null,
    duration_seconds: 180,
    added_at: '2024-01-01T00:00:00Z',
    acquisition_status: 'ready',
    artwork_url: null,
    failure_reason: null,
    year: null,
    genre: null,
    track_number: null,
    album_artist: null,
    isrc: null,
    audio_ref: null,
  });
  return partialOf<TrackResponse>({ ...defaults, ...overrides });
}

export function makePage(
  items: TrackResponse[],
  overrides: Partial<ListTracksResponse> = {},
): ListTracksResponse {
  return { ...listTracksResponseFactory.build({ items, limit: 20 }), ...overrides };
}

export function makeInfinite(pages: ListTracksResponse[]): InfiniteData<ListTracksResponse> {
  return { pages, pageParams: pages.map((_, i) => i) };
}

export function makePlaylistDetail(
  id: string,
  tracks: TrackResponse[],
  overrides: Partial<PlaylistDetailResponse> = {},
): PlaylistDetailResponse {
  return {
    ...playlistDetailResponseFactory.build({
      id: asPlaylistId(id),
      name: 'My Playlist',
      created_at: '2024-01-01T00:00:00Z',
      updated_at: '2024-01-01T00:00:00Z',
      tracks,
    }),
    ...overrides,
  };
}

export function newClient(): QueryClient {
  return new QueryClient();
}

export function registerUnfetchedQuery(client: QueryClient, queryKey: readonly unknown[]): void {
  client.getQueryCache().build(client, { queryKey });
}

export function seedTracksPrefix(client: QueryClient, pages: ListTracksResponse[]): void {
  client.setQueryData(libraryKeys.tracks('q', 'sort'), makeInfinite(pages));
}
