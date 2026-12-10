import type { PlaylistId, TrackId } from '@shared/catalog/core/ids';
import type { TrackResponse } from '@shared/catalog/core/track/response';
import type { Override, WireSchemas } from '@shared/wire';

export type PlaylistResponse = Override<WireSchemas['PlaylistResponse'], 'id', PlaylistId>;

export type ListPlaylistsResponse = Override<
  WireSchemas['ListPlaylistsResponse'],
  'items',
  readonly PlaylistResponse[]
>;

export type PlaylistDetailResponse = Override<
  Override<WireSchemas['PlaylistDetailResponse'], 'id', PlaylistId>,
  'tracks',
  readonly TrackResponse[]
>;

export type CreatePlaylistRequest = Required<WireSchemas['CreatePlaylistRequest']>;

export type AddTracksToPlaylistRequest = Required<
  Override<WireSchemas['AddTracksToPlaylistRequest'], 'track_ids', readonly TrackId[]>
>;

export type AddTracksToPlaylistResponse = WireSchemas['AddTracksToPlaylistResponse'];

export type RemoveTracksFromPlaylistRequest = Required<
  Override<WireSchemas['RemoveTracksFromPlaylistRequest'], 'track_ids', readonly TrackId[]>
>;

export type RemoveTracksFromPlaylistResponse = WireSchemas['RemoveTracksFromPlaylistResponse'];
