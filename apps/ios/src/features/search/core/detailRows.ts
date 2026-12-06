import type { DiscoveryResult } from '@shared/catalog';
import { albumYear, trackSubtitleWithFeaturing } from '@features/search/core/formatters';
import type { OwnedTrack } from '@features/search/core/ownedTrack';
import { albumExtras, trackExtras } from '@features/search/core/trackExtras';

export interface TrackRowModel {
  key: string;
  index: number;
  title: string;
  subtitle: string;
  imageUrl: string | null;
  trackPosition: number | null;
  durationSeconds: number | null;
  identityKey: string | undefined;
  owned: OwnedTrack | null;
  savingInBatch: boolean;
  onPress: () => void;
  onQuickSave: () => void;
}

export interface TrackRowDeps {
  ownedFor: (track: DiscoveryResult) => OwnedTrack | null;
  isSavingInBatch: (track: DiscoveryResult) => boolean;
  onTrackPress: (track: DiscoveryResult) => void;
  onQuickSave: (track: DiscoveryResult) => void;
}

export interface TrackRowPlace {
  index: number;
  fallbackKey: string;
}

export function toTrackRow(
  track: DiscoveryResult,
  place: TrackRowPlace,
  deps: TrackRowDeps,
): TrackRowModel {
  const extras = trackExtras(track.extras);
  return {
    key: track.sources[0]?.external_id ?? place.fallbackKey,
    index: place.index,
    title: track.title,
    subtitle: trackSubtitleWithFeaturing(track),
    imageUrl: track.image_url ?? null,
    trackPosition: extras.trackPosition,
    durationSeconds: extras.durationSeconds,
    identityKey: track.identity_key,
    owned: deps.ownedFor(track),
    savingInBatch: deps.isSavingInBatch(track),
    onPress: () => deps.onTrackPress(track),
    onQuickSave: () => deps.onQuickSave(track),
  };
}

export interface AlbumCardModel {
  key: string;
  title: string;
  imageUrl: string | null;
  year: string | null;
  trackCount: number | null;
  recordType: string | null;
  onPress: () => void;
}

export function toAlbumCard(
  album: DiscoveryResult,
  index: number,
  onAlbumPress: (album: DiscoveryResult) => void,
): AlbumCardModel {
  const extras = albumExtras(album.extras);
  return {
    key: `${album.title}-${album.sources[0]?.external_id ?? index}`,
    title: album.title,
    imageUrl: album.image_url ?? null,
    year: albumYear(album),
    trackCount: extras.trackCount,
    recordType: extras.recordType,
    onPress: () => onAlbumPress(album),
  };
}

export function toAlbumCards(
  albums: readonly DiscoveryResult[],
  onAlbumPress: (album: DiscoveryResult) => void,
): AlbumCardModel[] {
  return albums.map((album, index) => toAlbumCard(album, index, onAlbumPress));
}
