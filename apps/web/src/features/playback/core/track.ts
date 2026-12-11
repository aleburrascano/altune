import { strings } from '@generated/strings';

export interface TrackOrigin {
  readonly searchId?: string;
  readonly resultSignature?: string;
}

export interface QueueTrack {
  readonly key: string;
  readonly trackId: string | null;
  readonly title: string;
  readonly artist: string;
  readonly artworkUrl: string | null;
  readonly durationSeconds: number | null;
  readonly previewUrl: string | null;
  readonly searchId: string | null;
  readonly resultSignature: string | null;
}

export interface LibraryTrackInput extends TrackOrigin {
  readonly trackId: string;
  readonly title: string;
  readonly artist: string | null;
  readonly artworkUrl: string | null;
  readonly durationSeconds: number | null;
}

const PREVIEW_PREFIX = 'preview:';

export function libraryQueueTrack(input: LibraryTrackInput): QueueTrack {
  return {
    key: input.trackId,
    trackId: input.trackId,
    title: input.title,
    artist: input.artist ?? strings.playback.track.unknownArtist.title,
    artworkUrl: input.artworkUrl,
    durationSeconds: input.durationSeconds,
    previewUrl: null,
    searchId: input.searchId ?? null,
    resultSignature: input.resultSignature ?? null,
  };
}

export function previewQueueTrack(
  url: string,
  title: string,
  origin: TrackOrigin = {},
): QueueTrack {
  return {
    key: `${PREVIEW_PREFIX}${url}`,
    trackId: null,
    title,
    artist: strings.playback.preview.title,
    artworkUrl: null,
    durationSeconds: null,
    previewUrl: url,
    searchId: origin.searchId ?? null,
    resultSignature: origin.resultSignature ?? null,
  };
}
