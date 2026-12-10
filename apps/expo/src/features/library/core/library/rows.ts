import {
  withFeaturing,
  type AcquisitionStatus,
  type PlaylistDetailResponse,
  type PlaylistId,
  type PlaylistResponse,
  type TrackId,
  type TrackResponse,
} from '@shared/catalog';
import type { AlbumGroup, ArtistGroup } from '@features/library/core/library/groups';

export interface TrackRowData {
  readonly id: TrackId;
  readonly title: string;
  readonly artist: string;
  readonly artistLine: string;
  readonly album: string | null;
  readonly artworkUrl: string | null;
  readonly durationSeconds: number | null;
  readonly status: AcquisitionStatus;
  readonly failureMessage: string | null;
}

export function toTrackRow(track: TrackResponse): TrackRowData {
  return {
    id: track.id,
    title: track.title,
    artist: track.artist,
    artistLine: withFeaturing(track.artist, track.featured_artists),
    album: track.album,
    artworkUrl: track.artwork_url ?? null,
    durationSeconds: track.duration_seconds,
    status: track.acquisition_status,
    failureMessage: track.failure_message ?? null,
  };
}

export interface PlaylistTileData {
  readonly id: PlaylistId;
  readonly name: string;
  readonly trackCount: number;
  readonly previewArtworkUrls: readonly string[];
}

export function toPlaylistTile(playlist: PlaylistResponse): PlaylistTileData {
  return {
    id: playlist.id,
    name: playlist.name,
    trackCount: playlist.track_count,
    previewArtworkUrls: playlist.preview_artwork_urls,
  };
}

export interface PlaylistHeroData {
  readonly name: string;
  readonly trackCount: number;
  readonly previewArtworkUrls: readonly string[];
  readonly totalDurationSeconds: number | undefined;
}

export function toPlaylistHero(playlist: PlaylistDetailResponse): PlaylistHeroData {
  return {
    name: playlist.name,
    trackCount: playlist.track_count,
    previewArtworkUrls: playlist.preview_artwork_urls,
    totalDurationSeconds: playlist.total_duration_seconds,
  };
}

export interface AlbumTileData {
  readonly key: string;
  readonly album: string;
  readonly artist: string;
  readonly year: number | null;
  readonly artworkUrl: string | null;
}

export function toAlbumTile(album: AlbumGroup): AlbumTileData {
  return {
    key: album.key,
    album: album.album,
    artist: album.artist,
    year: album.year,
    artworkUrl: album.artwork_url,
  };
}

export interface ArtistTileData {
  readonly key: string;
  readonly artist: string;
  readonly artworkUrl: string | null;
}

export function toArtistTile(artist: ArtistGroup): ArtistTileData {
  return { key: artist.key, artist: artist.artist, artworkUrl: artist.artwork_url };
}

interface HasTrackId {
  readonly id: TrackId;
}

export function trackIdsOf(track: HasTrackId | null): TrackId[] {
  if (track == null) return [];
  return [track.id];
}

export function findById<Id, Item extends { readonly id: Id }>(
  items: readonly Item[],
  id: Id,
): Item | undefined {
  return items.find((item) => item.id === id);
}

export function findByKey<Item extends { readonly key: string }>(
  items: readonly Item[],
  key: string,
): Item | undefined {
  return items.find((item) => item.key === key);
}
