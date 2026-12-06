import { Linking } from 'react-native';

import type { DiscoveryResult, UnreleasedSearchHit, UnreleasedTrack } from '@shared/catalog';
import { warn } from '@shared/log';
import { realPhotoUrl } from '@features/search/core/artistPhoto';
import { hasManyVersions } from '@features/search/core/unreleasedTrack';
import { useUnreleasedCard, type UnreleasedCard } from '@features/search/view/useUnreleasedTracks';

export interface UnreleasedVersionModel {
  title: string;
  label: string | null;
  quality: string | null;
}

export interface UnreleasedRowModel {
  key: string;
  title: string;
  quality: string | null;
  coverUrl: string | null;
  openHost: string | null;
  hasMedia: boolean | null;
  versions: readonly UnreleasedVersionModel[];
  hasManyVersions: boolean;
  isReleased: boolean;
  useCard: () => UnreleasedCard;
}

export interface UnreleasedHitModel {
  hitKey: string;
  key: string;
  artistName: string;
  row: UnreleasedRowModel;
}

function openGenius(track: UnreleasedTrack): void {
  if (track.genius_url === null) return;
  Linking.openURL(track.genius_url).catch((error: unknown) => {
    warn('[detail] could not open the Genius page', {
      geniusId: track.genius_id,
      error: error instanceof Error ? error.message : String(error),
    });
  });
}

function openLink(track: UnreleasedTrack): void {
  if (track.open_url === null) return;
  Linking.openURL(track.open_url).catch((error: unknown) => {
    warn('[detail] could not open the track link', {
      key: track.key,
      error: error instanceof Error ? error.message : String(error),
    });
  });
}

export function toUnreleasedRow(
  track: UnreleasedTrack,
  artist: DiscoveryResult,
): UnreleasedRowModel {
  return {
    key: track.key,
    title: track.title,
    quality: track.quality,
    coverUrl: track.cover_url ?? realPhotoUrl(artist.image_url),
    openHost: track.open_host,
    hasMedia: track.has_media ?? null,
    versions: track.versions.map((version) => ({
      title: version.title,
      label: version.label,
      quality: version.quality,
    })),
    hasManyVersions: hasManyVersions(track),
    isReleased: track.off_streaming,
    useCard: () =>
      useUnreleasedCard({
        track,
        artist,
        openGenius: () => openGenius(track),
        openLink: () => openLink(track),
      }),
  };
}

export function toUnreleasedRows(
  tracks: readonly UnreleasedTrack[],
  artist: DiscoveryResult,
): UnreleasedRowModel[] {
  return tracks.map((track) => toUnreleasedRow(track, artist));
}

function hitArtist({ artist }: UnreleasedSearchHit): DiscoveryResult {
  const shown = { title: artist.name, subtitle: null, image_url: null };
  return { ...shown, kind: 'artist', confidence: 'high', sources: [], extras: {} };
}

export function toUnreleasedHit(hit: UnreleasedSearchHit): UnreleasedHitModel {
  return {
    hitKey: `${hit.artist.provider}:${hit.artist.external_id}:${hit.key}`,
    key: hit.key,
    artistName: hit.artist.name,
    row: toUnreleasedRow(hit, hitArtist(hit)),
  };
}
