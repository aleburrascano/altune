import type { TrackId } from '@shared/catalog/core/ids';
import { isReady } from '@shared/catalog/core/track/acquisition';
import type { FeaturedArtist, TrackResponse } from '@shared/catalog/core/track/response';

export type PlaybackSource =
  | { readonly kind: 'library'; readonly trackId: TrackId }
  | { readonly kind: 'preview'; readonly previewUrl: string };

export interface PlaybackTrack {
  readonly source: PlaybackSource;
  readonly title: string;
  readonly artist: string;
  readonly artworkUrl: string | null;
  readonly durationSeconds?: number | undefined;
  readonly featuredArtists?: readonly FeaturedArtist[] | undefined;
  readonly searchId?: string | undefined;
  readonly resultSignature?: string | undefined;
}

declare const trackKeyBrand: unique symbol;
export type TrackKey = string & { readonly [trackKeyBrand]: true };

export function trackKey(track: PlaybackTrack): TrackKey {
  return (
    track.source.kind === 'library'
      ? `library:${track.source.trackId}`
      : `preview:${track.source.previewUrl}`
  ) as TrackKey;
}

const TRACK_KEY_FORMAT = /^(library|preview):.+/;

export function parseTrackKey(value: unknown): TrackKey | null {
  return typeof value === 'string' && TRACK_KEY_FORMAT.test(value) ? (value as TrackKey) : null;
}

export function toPlaybackTrack(t: TrackResponse): PlaybackTrack {
  return {
    source: { kind: 'library', trackId: t.id },
    title: t.title,
    artist: t.artist,
    artworkUrl: t.artwork_url ?? null,
    durationSeconds: t.duration_seconds ?? undefined,
    featuredArtists: t.featured_artists,
  };
}

export function canPlay(acquisitionStatus: string | undefined | null): boolean {
  return isReady(acquisitionStatus);
}

interface PlayableQueue {
  readonly playable: readonly PlaybackTrack[];
  readonly startIndex: number;
}

export function buildPlayableQueue(
  tracks: readonly TrackResponse[],
  targetTrackId: TrackId | null,
): PlayableQueue {
  const playable: PlaybackTrack[] = [];
  for (const t of tracks) {
    if (canPlay(t.acquisition_status)) playable.push(toPlaybackTrack(t));
  }
  const startIndex = playable.findIndex(
    (t) => t.source.kind === 'library' && t.source.trackId === targetTrackId,
  );
  return { playable, startIndex: Math.max(0, startIndex) };
}
