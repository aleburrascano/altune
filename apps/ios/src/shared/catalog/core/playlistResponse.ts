import type { PlaylistId, TrackId } from '@shared/catalog/core/ids';
import type { TrackResponse } from '@shared/catalog/core/trackResponse';

export interface PlaylistResponse {
  readonly id: PlaylistId;
  readonly name: string;
  readonly track_count: number;
  readonly preview_artwork_urls: readonly string[];
  readonly created_at: string;
  readonly updated_at: string;
}

export interface ListPlaylistsResponse {
  readonly items: readonly PlaylistResponse[];
  readonly total: number;
}

export type PlaylistDetailResponse = PlaylistResponse & {
  readonly total_duration_seconds: number;
  readonly tracks: readonly TrackResponse[];
};

export interface CreatePlaylistRequest {
  readonly name: string;
}

export interface AddTracksToPlaylistRequest {
  readonly track_ids: readonly TrackId[];
}

export interface AddTracksToPlaylistResponse {
  readonly added: number;
  readonly skipped: number;
}

export interface RemoveTracksFromPlaylistRequest {
  readonly track_ids: readonly TrackId[];
}

export interface RemoveTracksFromPlaylistResponse {
  readonly removed: number;
}
